import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { CartContext, type CartContextValue } from './cartContext'
import {
  addLine,
  cartItemCount,
  cartSubtotal,
  loadCartLines,
  removeLine,
  saveCartLines,
  setLineQuantity,
  type CartLine,
  type NewCartLine,
} from './cartState'

export function CartProvider({ children }: { children: ReactNode }) {
  const [lines, setLines] = useState<CartLine[]>(() => loadCartLines(window.localStorage))

  useEffect(() => {
    saveCartLines(window.localStorage, lines)
  }, [lines])

  const addItem = useCallback<CartContextValue['addItem']>(
    (line: NewCartLine, quantity: number) => {
      const result = addLine(lines, line, quantity)
      if (result.added) setLines(result.lines)
      return result
    },
    [lines],
  )

  const setQuantity = useCallback((offerId: string, quantity: number) => {
    setLines((current) => setLineQuantity(current, offerId, quantity))
  }, [])

  const removeItem = useCallback((offerId: string) => {
    setLines((current) => removeLine(current, offerId))
  }, [])

  const clear = useCallback(() => setLines([]), [])

  const value = useMemo<CartContextValue>(
    () => ({
      lines,
      itemCount: cartItemCount(lines),
      subtotal: cartSubtotal(lines),
      addItem,
      setQuantity,
      removeItem,
      clear,
    }),
    [lines, addItem, setQuantity, removeItem, clear],
  )

  return <CartContext.Provider value={value}>{children}</CartContext.Provider>
}
