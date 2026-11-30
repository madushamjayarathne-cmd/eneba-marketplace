package store

import (
	"context"
	"fmt"
	"time"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"gorm.io/gorm"
)

// OrderStore implements service.OrderRepository. Every query filters by user_id in SQL, so ownership is enforced at the data layer as well as the service.
type OrderStore struct {
	db   *gorm.DB
	keys service.KeyDecrypter
}

func NewOrderStore(db *gorm.DB, keys service.KeyDecrypter) *OrderStore {
	return &OrderStore{db: db, keys: keys}
}

// VerifyKeyCipher decrypts one stored key to confirm the configured encryption key matches the one used to seed the database.
// It prefers a sold key because those are the ones customers see. An empty table passes. This checks one row only, not every row.
func (s *OrderStore) VerifyKeyCipher(ctx context.Context) error {
	var rows []keyRow
	err := s.db.WithContext(ctx).Raw(
		`SELECT ciphertext, nonce FROM digital_keys
		 ORDER BY (status = 'sold') DESC, id
		 LIMIT 1`,
	).Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("load sample key: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}
	if _, err := s.keys.Decrypt(rows[0].Ciphertext, rows[0].Nonce); err != nil {
		return fmt.Errorf("stored digital keys cannot be decrypted with KEY_ENCRYPTION_KEY; it must match the key used to seed this database: %w", err)
	}
	return nil
}

type orderSummaryRow struct {
	ID         string
	Status     string
	TotalCents int64
	Currency   string
	ItemCount  int64
	CreatedAt  time.Time
}

func (s *OrderStore) ListOrders(ctx context.Context, userID string, page, pageSize int) ([]service.OrderSummary, int, error) {
	db := s.db.WithContext(ctx)

	var total int64
	if err := db.Raw(`SELECT COUNT(*) FROM orders WHERE user_id = ?::uuid`, userID).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count orders: %w", err)
	}

	var rows []orderSummaryRow
	err := db.Raw(
		`SELECT o.id::text AS id, o.status, o.total_cents, o.currency::text AS currency, o.created_at,
		        (SELECT COUNT(*) FROM order_items oi WHERE oi.order_id = o.id) AS item_count
		 FROM orders o
		 WHERE o.user_id = ?::uuid
		 ORDER BY o.created_at DESC, o.id DESC
		 LIMIT ? OFFSET ?`,
		userID, pageSize, (page-1)*pageSize,
	).Scan(&rows).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list orders: %w", err)
	}

	out := make([]service.OrderSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, service.OrderSummary{
			ID:         r.ID,
			Status:     r.Status,
			TotalCents: r.TotalCents,
			Currency:   r.Currency,
			ItemCount:  int(r.ItemCount),
			CreatedAt:  r.CreatedAt,
		})
	}
	return out, int(total), nil
}

type keyRow struct {
	OrderItemID string
	Ciphertext  []byte
	Nonce       []byte
}

func (s *OrderStore) GetOrder(ctx context.Context, userID, orderID string) (service.Order, error) {
	db := s.db.WithContext(ctx)

	var headers []orderHeaderRow
	err := db.Raw(
		`SELECT id::text AS id, status, total_cents, currency::text AS currency, created_at
		 FROM orders
		 WHERE id = ?::uuid AND user_id = ?::uuid`,
		orderID, userID,
	).Scan(&headers).Error
	if err != nil {
		return service.Order{}, fmt.Errorf("get order: %w", err)
	}
	if len(headers) == 0 {
		return service.Order{}, service.ErrNotFound
	}
	// Reuse the checkout reader so both paths return identical order shapes.
	order, err := (&checkoutTx{db: db}).loadOrderItems(ctx, headers[0])
	if err != nil {
		return service.Order{}, err
	}

	var keys []keyRow
	err = db.Raw(
		`SELECT dk.order_item_id::text AS order_item_id, dk.ciphertext, dk.nonce
		 FROM digital_keys dk
		 JOIN order_items oi ON oi.id = dk.order_item_id
		 WHERE oi.order_id = ?::uuid AND dk.status = 'sold'
		 ORDER BY dk.allocated_at, dk.id`,
		order.ID,
	).Scan(&keys).Error
	if err != nil {
		return service.Order{}, fmt.Errorf("load keys: %w", err)
	}

	index := make(map[string]int, len(order.Items))
	for i, item := range order.Items {
		index[item.ID] = i
	}
	for _, k := range keys {
		plain, err := s.keys.Decrypt(k.Ciphertext, k.Nonce)
		if err != nil {
			return service.Order{}, fmt.Errorf("decrypt key: %w", err)
		}
		if i, ok := index[k.OrderItemID]; ok {
			order.Items[i].Keys = append(order.Items[i].Keys, string(plain))
		}
	}
	return order, nil
}
