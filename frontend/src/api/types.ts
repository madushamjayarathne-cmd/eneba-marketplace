// Response shapes mirror the Go handlers in backend/internal/httpapi.

export interface PlatformRef {
  code: string
  name: string
}

export interface RegionRef {
  code: string
  name: string
}

export type ProductKind = 'game' | 'gift_card' | 'subscription'

export interface ProductCard {
  id: string
  slug: string
  name: string
  kind: ProductKind
  platform: PlatformRef | null
  region: RegionRef | null
  image_url: string | null
  msrp_cents: number | null
  min_price_cents: number
  currency: string
  offers_count: number
}

export interface ProductDetail extends ProductCard {
  description: string
}

export interface Offer {
  id: string
  seller: { id: string; name: string }
  price_cents: number
  currency: string
  in_stock: boolean
}

export interface ProductPage {
  items: ProductCard[]
  page: number
  page_size: number
  total: number
}

export interface BlockMeta {
  key: string
  type: string
  title: string
  position: number
}

export interface BannerItem {
  title: string
  image_url: string
  link: string
}

export interface BannerBlock {
  key: string
  type: 'banner'
  title: string
  items: BannerItem[]
}

export interface ProductRowBlock {
  key: string
  type: 'product_row'
  title: string
  items: ProductCard[]
}

export type HomeBlock = BannerBlock | ProductRowBlock

export interface SearchSuggestion {
  slug: string
  name: string
  score: number
}

export interface User {
  id: string
  email: string
  first_name: string
  last_name: string
}

export type OrderStatus = 'pending' | 'paid' | 'fulfilled' | 'failed'

export interface OrderSummary {
  id: string
  status: OrderStatus
  total_cents: number
  currency: string
  item_count: number
  created_at: string
}

export interface OrderItemDetail {
  id: string
  offer_id: string
  product_name: string
  seller_name: string
  unit_price_cents: number
  quantity: number
  image_url: string | null
  keys: string[]
}

export interface OrderDetail {
  id: string
  status: OrderStatus
  total_cents: number
  currency: string
  created_at: string
  items: OrderItemDetail[]
}

export interface CheckoutRequest {
  items: { offer_id: string; quantity: number }[]
  payment: { method: 'card'; card_token: string }
}

export interface CheckoutResponse {
  order: { id: string; status: OrderStatus; total_cents: number; currency: string; created_at: string }
}
