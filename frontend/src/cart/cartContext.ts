import { createContext } from 'react'
import type { AddLineResult, CartLine, NewCartLine } from './cartState'

export interface CartContextValue {
  lines: CartLine[]
  itemCount: number
  subtotal: { cents: number; currency: string } | null
  addItem: (line: NewCartLine, quantity: number) => AddLineResult
  setQuantity: (offerId: string, quantity: number) => void
  removeItem: (offerId: string) => void
  clear: () => void
}

export const CartContext = createContext<CartContextValue | null>(null)
