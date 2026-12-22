export interface ExploreGenre {
  id: number
  name: string
  slug: string
  description?: string
  game_count?: number
  cover_image_url?: string
}

export interface ExploreTag {
  id: number
  name: string
  slug: string
  game_count?: number
  cover_image_url?: string
}

export interface ExploreMedia {
  id?: number
  media_type?: string
  url?: string
  thumbnail_url?: string
  caption?: string
}

export interface ExploreGame {
  id: number
  name: string
  slug: string
  short_description?: string
  description?: string
  developer?: string
  publisher?: string
  release_date?: string | null
  price: number
  discount_price: number
  base_price?: number
  effective_price?: number
  seasonal_sale_id?: number
  seasonal_sale_name?: string
  seasonal_sale_slug?: string
  sale_discount_amount?: number
  sale_discount_type?: string
  currency?: string
  is_free: boolean
  status?: string
  content_type?: string
  base_game_id?: number | null
  base_game?: ExploreGame | null
  cover_image_url?: string
  header_image_url?: string
  rating_average: number
  rating_count: number
  genres?: ExploreGenre[]
  tags?: ExploreTag[]
  media?: ExploreMedia[]
  platforms?: string[]
  demo_available?: boolean
  demo_slug?: string
  demo_name?: string
  is_owned?: boolean
}

export interface ExplorePagination {
  page: number
  limit: number
  total: number
  total_pages: number
}

export interface ExploreGameListResponse {
  data: ExploreGame[]
  pagination: ExplorePagination
}

export interface ExploreGenreListResponse {
  data: ExploreGenre[]
}

export interface ExploreTagListResponse {
  data: ExploreTag[]
}

export interface ExploreStudio {
  name: string
  role?: string
  game_count: number
  avg_rating: number
  cover_image_url?: string
}

export interface ExploreStudioListResponse {
  data: ExploreStudio[]
  pagination: ExplorePagination
}

export interface ExploreReviewGame {
  id: number
  name: string
  slug: string
  cover_image_url?: string
  header_image_url?: string
  content_type?: string
  developer?: string
  release_date?: string | null
  is_free: boolean
  price: number
  discount_price: number
  effective_price?: number
  base_price?: number
  tags?: ExploreTag[]
  genres?: ExploreGenre[]
}

export interface ExploreReview {
  id: number
  game_id: number
  rating: number
  review_text: string
  created_at: string
  updated_at?: string
  user: {
    id: number
    name?: string
    display_name?: string
    avatar?: string
  }
  game?: ExploreReviewGame
}

export interface ExploreCommunityReviewsResponse {
  data: ExploreReview[]
  pagination: ExplorePagination
  summary?: {
    total_reviews: number
    average_rating: number
  }
}
