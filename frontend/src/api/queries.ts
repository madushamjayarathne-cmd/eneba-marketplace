import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, apiRequest } from './client'
import type {
  BlockMeta,
  CheckoutRequest,
  CheckoutResponse,
  HomeBlock,
  Offer,
  OrderDetail,
  OrderSummary,
  PlatformRef,
  ProductDetail,
  ProductPage,
  RegionRef,
  SearchSuggestion,
  User,
} from './types'
import type { SortValue } from '../lib/catalogParams'

const ORDER_POLL_MS = 3000

export interface OrderPage {
  items: OrderSummary[]
  page: number
  page_size: number
  total: number
}

export const queryKeys = {
  homeBlocks: ['home', 'blocks'] as const,
  homeBlock: (key: string) => ['home', 'block', key] as const,
  platforms: ['catalog', 'platforms'] as const,
  regions: ['catalog', 'regions'] as const,
  products: (query: string) => ['products', query] as const,
  product: (slug: string) => ['product', slug] as const,
  offers: (slug: string, sort: SortValue) => ['product', slug, 'offers', sort] as const,
  search: (q: string) => ['search', q] as const,
  me: ['auth', 'me'] as const,
  orders: ['orders'] as const,
  orderList: (page: number) => ['orders', 'list', page] as const,
  order: (id: string) => ['orders', 'detail', id] as const,
}

const CATALOG_STALE_MS = 5 * 60_000

export function useHomeBlocks() {
  return useQuery({
    queryKey: queryKeys.homeBlocks,
    queryFn: async () => (await apiRequest<{ blocks: BlockMeta[] }>('/home/blocks')).blocks,
  })
}

// throwOnError routes failures to the nearest error boundary, so one failing block does not blank the page.
export function useHomeBlock(key: string) {
  return useQuery({
    queryKey: queryKeys.homeBlock(key),
    queryFn: ({ signal }) => apiRequest<HomeBlock>(`/home/blocks/${encodeURIComponent(key)}`, { signal }),
    throwOnError: true,
  })
}

export function usePlatforms() {
  return useQuery({
    queryKey: queryKeys.platforms,
    queryFn: async () => (await apiRequest<{ platforms: PlatformRef[] }>('/platforms')).platforms,
    staleTime: CATALOG_STALE_MS,
  })
}

export function useRegions() {
  return useQuery({
    queryKey: queryKeys.regions,
    queryFn: async () => (await apiRequest<{ regions: RegionRef[] }>('/regions')).regions,
    staleTime: CATALOG_STALE_MS,
  })
}

// The URL query string is the cache key, so filter changes and back-navigation reuse cached pages.
export function useProducts(query: string) {
  return useQuery({
    queryKey: queryKeys.products(query),
    queryFn: ({ signal }) => apiRequest<ProductPage>(`/products${query ? `?${query}` : ''}`, { signal }),
    placeholderData: keepPreviousData,
  })
}

export function useProduct(slug: string) {
  return useQuery({
    queryKey: queryKeys.product(slug),
    queryFn: async ({ signal }) =>
      (await apiRequest<{ product: ProductDetail }>(`/products/${encodeURIComponent(slug)}`, { signal })).product,
  })
}

export function useOffers(slug: string, sort: SortValue) {
  return useQuery({
    queryKey: queryKeys.offers(slug, sort),
    queryFn: async ({ signal }) =>
      (
        await apiRequest<{ offers: Offer[] }>(
          `/products/${encodeURIComponent(slug)}/offers?${new URLSearchParams({ sort })}`,
          { signal },
        )
      ).offers,
  })
}

export function useSearchSuggestions(q: string) {
  return useQuery({
    queryKey: queryKeys.search(q),
    queryFn: async ({ signal }) =>
      (
        await apiRequest<{ suggestions: SearchSuggestion[] }>(
          `/search?${new URLSearchParams({ q, limit: '8' })}`,
          { signal },
        )
      ).suggestions,
    enabled: q.length >= 2,
    staleTime: 60_000,
    placeholderData: keepPreviousData,
  })
}

// A 401 means "signed out", which is a normal state, so it resolves to null instead of an error.
export function useCurrentUser() {
  return useQuery({
    queryKey: queryKeys.me,
    queryFn: async (): Promise<User | null> => {
      try {
        return (await apiRequest<{ user: User }>('/auth/me')).user
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) return null
        throw error
      }
    },
    staleTime: 60_000,
  })
}

export function useLogin() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: { email: string; password: string }) =>
      apiRequest<{ user: User }>('/auth/login', { method: 'POST', body: input }),
    onSuccess: ({ user }) => {
      queryClient.setQueryData(queryKeys.me, user)
    },
  })
}

export interface RegisterInput {
  first_name: string
  last_name: string
  email: string
  password: string
  confirm_password: string
}

export function useRegister() {
  return useMutation({
    mutationFn: (input: RegisterInput) =>
      apiRequest<{ user: User }>('/auth/register', { method: 'POST', body: input }),
  })
}

// The server derives the account from the session cookie. Only names can change here; email stays read-only.
export function useUpdateProfile() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (input: { first_name: string; last_name: string }) =>
      apiRequest<{ user: User }>('/auth/me', { method: 'PATCH', body: input }),
    onSuccess: ({ user }) => {
      queryClient.setQueryData(queryKeys.me, user)
    },
  })
}

export function useLogout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => apiRequest<void>('/auth/logout', { method: 'POST' }),
    onSettled: () => {
      queryClient.setQueryData(queryKeys.me, null)
      queryClient.removeQueries({ queryKey: queryKeys.orders })
    },
  })
}

export function useCheckout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ request, idempotencyKey }: { request: CheckoutRequest; idempotencyKey: string }) =>
      apiRequest<CheckoutResponse>('/checkout', {
        method: 'POST',
        body: request,
        headers: { 'Idempotency-Key': idempotencyKey },
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.orders })
    },
  })
}

export function useOrderList(page: number) {
  return useQuery({
    queryKey: queryKeys.orderList(page),
    queryFn: ({ signal }) =>
      apiRequest<OrderPage>(`/orders?${new URLSearchParams({ page: String(page) })}`, { signal }),
    placeholderData: keepPreviousData,
  })
}

export function useOrder(id: string) {
  return useQuery({
    queryKey: queryKeys.order(id),
    queryFn: async ({ signal }) =>
      (await apiRequest<{ order: OrderDetail }>(`/orders/${encodeURIComponent(id)}`, { signal })).order,
    // Payment and key allocation finish asynchronously, so pending orders are polled until they settle.
    refetchInterval: (query) => (query.state.data?.status === 'pending' ? ORDER_POLL_MS : false),
  })
}
