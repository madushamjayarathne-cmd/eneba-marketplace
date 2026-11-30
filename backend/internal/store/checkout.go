package store

import (
	"context"
	"fmt"
	"time"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/service"
	"gorm.io/gorm"
)

// CheckoutStore implements service.CheckoutRepository.
type CheckoutStore struct {
	db *gorm.DB
}

func NewCheckoutStore(db *gorm.DB) *CheckoutStore {
	return &CheckoutStore{db: db}
}

// WithCheckoutTx runs fn in one transaction. The advisory lock serialises requests with the same user and key, so a retry waits for the first attempt to commit and then sees its order.
func (s *CheckoutStore) WithCheckoutTx(ctx context.Context, userID, key string, fn func(tx service.CheckoutTx) (service.Order, bool, error)) (service.Order, bool, error) {
	var order service.Order
	var created bool
	err := s.db.WithContext(ctx).Transaction(func(gtx *gorm.DB) error {
		if err := gtx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", userID+":"+key).Error; err != nil {
			return fmt.Errorf("acquire checkout lock: %w", err)
		}
		o, c, err := fn(&checkoutTx{db: gtx})
		if err != nil {
			return err
		}
		order, created = o, c
		return nil
	})
	if err != nil {
		return service.Order{}, false, err
	}
	return order, created, nil
}

type checkoutTx struct {
	db *gorm.DB
}

type orderHeaderRow struct {
	ID         string
	Status     string
	TotalCents int64
	Currency   string
	CreatedAt  time.Time
}

type orderLineRow struct {
	ID             string
	OfferID        string
	ProductName    string
	SellerName     string
	UnitPriceCents int64
	Quantity       int
	ImageURL       string
}

func (t *checkoutTx) FindOrderByKey(ctx context.Context, userID, key string) (service.Order, bool, error) {
	var headers []orderHeaderRow
	err := t.db.WithContext(ctx).Raw(
		`SELECT id::text AS id, status, total_cents, currency::text AS currency, created_at
		 FROM orders
		 WHERE user_id = ?::uuid AND idempotency_key = ?`,
		userID, key,
	).Scan(&headers).Error
	if err != nil {
		return service.Order{}, false, fmt.Errorf("find order by key: %w", err)
	}
	if len(headers) == 0 {
		return service.Order{}, false, nil
	}
	order, err := t.loadOrderItems(ctx, headers[0])
	if err != nil {
		return service.Order{}, false, err
	}
	return order, true, nil
}

func (t *checkoutTx) loadOrderItems(ctx context.Context, h orderHeaderRow) (service.Order, error) {
	var lines []orderLineRow
	err := t.db.WithContext(ctx).Raw(
		`SELECT oi.id::text AS id, oi.offer_id::text AS offer_id,
		        oi.product_name_snapshot AS product_name, oi.seller_name_snapshot AS seller_name,
		        oi.unit_price_cents, oi.quantity, COALESCE(p.image_url, '') AS image_url
		 FROM order_items oi
		 LEFT JOIN offers o ON o.id = oi.offer_id
		 LEFT JOIN products p ON p.id = o.product_id
		 WHERE oi.order_id = ?::uuid
		 ORDER BY oi.id`,
		h.ID,
	).Scan(&lines).Error
	if err != nil {
		return service.Order{}, fmt.Errorf("load order items: %w", err)
	}
	items := make([]service.OrderItem, 0, len(lines))
	for _, l := range lines {
		items = append(items, service.OrderItem{
			ID:             l.ID,
			OfferID:        l.OfferID,
			ProductName:    l.ProductName,
			SellerName:     l.SellerName,
			UnitPriceCents: l.UnitPriceCents,
			Quantity:       l.Quantity,
			ImageURL:       l.ImageURL,
		})
	}
	return service.Order{
		ID:         h.ID,
		Status:     h.Status,
		TotalCents: h.TotalCents,
		Currency:   h.Currency,
		CreatedAt:  h.CreatedAt,
		Items:      items,
	}, nil
}

type pricedOfferRow struct {
	OfferID     string
	ProductName string
	SellerName  string
	PriceCents  int64
	Currency    string
}

func (t *checkoutTx) PriceOffers(ctx context.Context, offerIDs []string) ([]service.PricedOffer, error) {
	var rows []pricedOfferRow
	err := t.db.WithContext(ctx).Raw(
		`SELECT o.id::text AS offer_id, p.name AS product_name, s.name AS seller_name,
		        o.price_cents, o.currency::text AS currency
		 FROM offers o
		 JOIN products p ON p.id = o.product_id
		 JOIN sellers s ON s.id = o.seller_id
		 WHERE o.id IN ? AND o.is_active`,
		offerIDs,
	).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("price offers: %w", err)
	}
	out := make([]service.PricedOffer, 0, len(rows))
	for _, r := range rows {
		out = append(out, service.PricedOffer{
			OfferID:     r.OfferID,
			ProductName: r.ProductName,
			SellerName:  r.SellerName,
			PriceCents:  r.PriceCents,
			Currency:    r.Currency,
		})
	}
	return out, nil
}

// ReserveKeys row-locks available keys. SKIP LOCKED means concurrent buyers never wait on each other, and never receive the same key.
func (t *checkoutTx) ReserveKeys(ctx context.Context, offerID string, quantity int) ([]string, error) {
	var rows []struct{ ID string }
	err := t.db.WithContext(ctx).Raw(
		`SELECT id::text AS id
		 FROM digital_keys
		 WHERE offer_id = ?::uuid AND status = 'available'
		 ORDER BY id
		 LIMIT ?
		FOR UPDATE SKIP LOCKED`,
		offerID, quantity,
	).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("reserve keys: %w", err)
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	return ids, nil
}

func (t *checkoutTx) CreateOrder(ctx context.Context, userID, key, currency string, totalCents int64, lines []service.PricedLine) (service.Order, error) {
	db := t.db.WithContext(ctx)

	var header orderHeaderRow
	err := db.Raw(
		`INSERT INTO orders (user_id, status, total_cents, currency, idempotency_key)
		 VALUES (?::uuid, 'fulfilled', ?, ?, ?)
		 RETURNING id::text AS id, status, total_cents, currency::text AS currency, created_at`,
		userID, totalCents, currency, key,
	).Row().Scan(&header.ID, &header.Status, &header.TotalCents, &header.Currency, &header.CreatedAt)
	if err != nil {
		return service.Order{}, fmt.Errorf("insert order: %w", err)
	}

	items := make([]service.OrderItem, 0, len(lines))
	for _, line := range lines {
		var itemID string
		err := db.Raw(
			`INSERT INTO order_items (order_id, offer_id, product_name_snapshot, seller_name_snapshot, unit_price_cents, quantity)
			 VALUES (?::uuid, ?::uuid, ?, ?, ?, ?)
			 RETURNING id::text`,
			header.ID, line.OfferID, line.ProductName, line.SellerName, line.UnitPriceCents, line.Quantity,
		).Row().Scan(&itemID)
		if err != nil {
			return service.Order{}, fmt.Errorf("insert order item: %w", err)
		}

		res := db.Exec(
			`UPDATE digital_keys
			 SET status = 'sold', order_item_id = ?::uuid, allocated_at = now()
			 WHERE id IN ? AND status = 'available'`,
			itemID, line.KeyIDs,
		)
		if res.Error != nil {
			return service.Order{}, fmt.Errorf("allocate keys: %w", res.Error)
		}
		if res.RowsAffected != int64(len(line.KeyIDs)) {
			return service.Order{}, fmt.Errorf("allocate keys: updated %d of %d reserved keys", res.RowsAffected, len(line.KeyIDs))
		}

		items = append(items, service.OrderItem{
			ID:             itemID,
			OfferID:        line.OfferID,
			ProductName:    line.ProductName,
			SellerName:     line.SellerName,
			UnitPriceCents: line.UnitPriceCents,
			Quantity:       line.Quantity,
		})
	}

	return service.Order{
		ID:         header.ID,
		Status:     header.Status,
		TotalCents: header.TotalCents,
		Currency:   header.Currency,
		CreatedAt:  header.CreatedAt,
		Items:      items,
	}, nil
}
