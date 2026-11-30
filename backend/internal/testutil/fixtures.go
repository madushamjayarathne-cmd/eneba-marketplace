package testutil

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/madushamjayarathne-cmd/eneba-marketplace/internal/platform"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// TestPassword is the password given to every fixture user.
const TestPassword = "test-password-123"

// KeyPrefix starts every digital key code created by Fixture.AddOffer.
const KeyPrefix = "FIXKEY-"

var fixtureCounter atomic.Uint64

// TestUser is a fixture account. Password is the plain-text value for logging in.
type TestUser struct {
	ID       string
	Email    string
	Password string
}

// Fixture creates isolated sellers, products, offers, keys and users. Cleanup runs when the test ends.
type Fixture struct {
	t          *testing.T
	db         *gorm.DB
	cipher     *platform.KeyCipher
	sellerIDs  []string
	productIDs []string
	offerIDs   []string
	emails     []string
}

// NewFixture uses the seeded test database. Tests are skipped when TEST_DATABASE_URL is unset.
func NewFixture(t *testing.T) *Fixture {
	t.Helper()
	db := SeededDB(t)
	f := &Fixture{t: t, db: db, cipher: Cipher(t)}
	t.Cleanup(f.cleanup)
	return f
}

// AddOffer creates a product with one seller offer and keyCount available keys. It returns the offer ID.
func (f *Fixture) AddOffer(priceCents int64, keyCount int) string {
	f.t.Helper()
	tag := f.nextTag()
	sellerID := f.insertID(`INSERT INTO sellers (name) VALUES (?) RETURNING id::text`, "Fixture Seller "+tag)
	productID := f.insertID(`INSERT INTO products (slug, name, kind, platform_id, region_id)
		VALUES (?, ?, 'game', (SELECT id FROM platforms ORDER BY id LIMIT 1), (SELECT id FROM regions ORDER BY id LIMIT 1))
		RETURNING id::text`, "fixture-"+tag, "Fixture Game "+tag)
	offerID := f.insertID(`INSERT INTO offers (product_id, seller_id, price_cents, currency)
		VALUES (?::uuid, ?::uuid, ?, 'EUR') RETURNING id::text`, productID, sellerID, priceCents)

	for i := 1; i <= keyCount; i++ {
		ciphertext, nonce, err := f.cipher.Encrypt([]byte(fmt.Sprintf("%s%s-%03d", KeyPrefix, tag, i)))
		if err != nil {
			f.t.Fatalf("encrypt fixture key: %v", err)
		}
		if err := f.db.Exec(`INSERT INTO digital_keys (offer_id, ciphertext, nonce, status)
			VALUES (?::uuid, ?, ?, 'available')`, offerID, ciphertext, nonce).Error; err != nil {
			f.t.Fatalf("insert fixture key: %v", err)
		}
	}

	f.sellerIDs = append(f.sellerIDs, sellerID)
	f.productIDs = append(f.productIDs, productID)
	f.offerIDs = append(f.offerIDs, offerID)
	return offerID
}

// AddUser creates an account with a bcrypt hash at MinCost, which keeps tests fast.
func (f *Fixture) AddUser() TestUser {
	f.t.Helper()
	email := f.UniqueEmail()
	hash, err := bcrypt.GenerateFromPassword([]byte(TestPassword), bcrypt.MinCost)
	if err != nil {
		f.t.Fatalf("hash fixture password: %v", err)
	}
	id := f.insertID(`INSERT INTO users (email, password_hash) VALUES (?, ?) RETURNING id::text`, email, string(hash))
	return TestUser{ID: id, Email: email, Password: TestPassword}
}

// CountKeys returns how many digital keys for an offer have the given status (available, reserved or sold).
func (f *Fixture) CountKeys(offerID, status string) int64 {
	f.t.Helper()
	var n int64
	if err := f.db.Raw(`SELECT COUNT(*) FROM digital_keys WHERE offer_id = ?::uuid AND status = ?`, offerID, status).Row().Scan(&n); err != nil {
		f.t.Fatalf("count fixture keys: %v", err)
	}
	return n
}

// CountOrders returns how many orders a user owns.
func (f *Fixture) CountOrders(userID string) int64 {
	f.t.Helper()
	var n int64
	if err := f.db.Raw(`SELECT COUNT(*) FROM orders WHERE user_id = ?::uuid`, userID).Row().Scan(&n); err != nil {
		f.t.Fatalf("count fixture orders: %v", err)
	}
	return n
}

// UniqueEmail returns an address that no other test uses, and tracks it for cleanup. Use it when a test registers a user through the API.
func (f *Fixture) UniqueEmail() string {
	email := fmt.Sprintf("buyer-%s@example.test", f.nextTag())
	f.emails = append(f.emails, email)
	return email
}

func (f *Fixture) insertID(query string, args ...any) string {
	f.t.Helper()
	var id string
	if err := f.db.Raw(query, args...).Row().Scan(&id); err != nil {
		f.t.Fatalf("insert fixture row: %v", err)
	}
	return id
}

func (f *Fixture) nextTag() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), fixtureCounter.Add(1))
}

// cleanup deletes in foreign-key order. Keys reference order items, and orders reference users and offers.
func (f *Fixture) cleanup() {
	exec := func(query string, args []string) {
		if len(args) == 0 {
			return
		}
		if err := f.db.Exec(query, args).Error; err != nil {
			f.t.Errorf("fixture cleanup %q: %v", query, err)
		}
	}
	exec(`DELETE FROM digital_keys WHERE offer_id IN ?`, f.offerIDs)
	exec(`DELETE FROM orders WHERE user_id IN (SELECT id FROM users WHERE email IN ?)`, f.emails)
	exec(`DELETE FROM orders WHERE id IN (SELECT order_id FROM order_items WHERE offer_id IN ?)`, f.offerIDs)
	exec(`DELETE FROM users WHERE email IN ?`, f.emails)
	exec(`DELETE FROM offers WHERE id IN ?`, f.offerIDs)
	exec(`DELETE FROM products WHERE id IN ?`, f.productIDs)
	exec(`DELETE FROM sellers WHERE id IN ?`, f.sellerIDs)
}
