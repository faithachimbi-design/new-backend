export interface User {
  id: number;
  username: string;
  name: string;
  email: string;
  phone?: string;
  password_hash: string;
  account_type: 'REGULAR' | 'SELLER' | 'BUSINESS' | 'ADMIN';
  status: 'ACTIVE' | 'SUSPENDED' | 'BANNED' | 'DEACTIVATED';
  avatar_url?: string;
  cover_url?: string;
  is_email_verified: boolean;
  is_phone_verified: boolean;
  is_identity_verified: boolean;
  verification_status: 'NONE' | 'PENDING' | 'VERIFIED' | 'REJECTED' | 'EXPIRED';
  verified_at?: string;
  verification_expires_at?: string;
  last_seen_at?: string;
  posts_count: number;
  followers_count: number;
  following_count: number;
  friends_count: number;
  created_at: string;
  updated_at: string;
}

export interface UserProfile {
  user_id: number;
  bio?: string;
  education?: string;
  work?: string;
  location?: string;
  website?: string;
  date_of_birth?: string;
  interests?: string;
  created_at: string;
  updated_at: string;
}

export interface UserPrivacy {
  user_id: number;
  profile_visibility: 'PUBLIC' | 'FRIENDS' | 'PRIVATE';
  message_permission: 'EVERYONE' | 'FRIENDS' | 'NOBODY';
  friend_request_permission: 'EVERYONE' | 'FRIENDS_OF_FRIENDS' | 'NOBODY';
  show_email: boolean;
  show_phone: boolean;
  show_last_seen: boolean;
}

export interface UserSession {
  id: number;
  user_id: number;
  session_token: string;
  ip_address?: string;
  user_agent?: string;
  last_activity_at: string;
  expires_at: string;
  created_at: string;
}

export interface Friendship {
  id: number;
  requester_id: number;
  addressee_id: number;
  status: 'PENDING' | 'ACCEPTED' | 'DECLINED' | 'BLOCKED';
  created_at: string;
  updated_at: string;
}

export interface Block {
  id: number;
  blocker_id: number;
  blocked_id: number;
  created_at: string;
}

export interface Follow {
  id: number;
  follower_id: number;
  following_id: number;
  created_at: string;
}

export interface BusinessPage {
  id: number;
  owner_user_id: number;
  name: string;
  username: string;
  description?: string;
  category?: string;
  logo_url?: string;
  cover_url?: string;
  location?: string;
  phone?: string;
  website?: string;
  opening_hours?: any;
  followers_count: number;
  is_verified: boolean;
  is_active: boolean;
  created_at: string;
}

export interface PostMedia {
  id: number;
  post_id: number;
  media_type: 'IMAGE' | 'VIDEO' | 'AUDIO';
  media_url: string;
  thumbnail_url?: string;
  width?: number;
  height?: number;
  duration_seconds?: number;
  sort_order: number;
  created_at: string;
}

export interface PostReaction {
  id: number;
  post_id: number;
  user_id: number;
  reaction_type: 'LIKE' | 'LOVE' | 'HAHA' | 'WOW' | 'SAD' | 'ANGRY';
  created_at: string;
}

export interface Post {
  id: number;
  user_id: number;
  business_page_id?: number | null;
  post_type: 'TEXT' | 'PHOTO' | 'VIDEO' | 'POLL' | 'REEL' | 'PRODUCT';
  content: string;
  visibility: 'PUBLIC' | 'FRIENDS' | 'PRIVATE';
  likes_count: number;
  comments_count: number;
  shares_count: number;
  views_count: number;
  is_sponsored: boolean;
  is_deleted: boolean;
  tagged_user_ids?: number[];
  shared_post_id?: number | null;
  created_at: string;
  updated_at: string;
  media?: PostMedia[];
  user?: Partial<User> | null;
  shared_post?: Post | null;
  reactions_summary?: Record<string, number>;
  user_reaction?: string | null;
  is_saved?: boolean;
}

export interface Comment {
  id: number;
  post_id: number;
  user_id: number;
  parent_id?: number | null;
  content: string;
  likes: number;
  replies_count: number;
  is_deleted: boolean;
  created_at: string;
  updated_at: string;
  user?: Partial<User> | null;
}

export interface Like {
  id: number;
  user_id: number;
  post_id: number;
  created_at: string;
}

export interface SavedPost {
  id: number;
  user_id: number;
  post_id: number;
  created_at: string;
}

export interface Story {
  id: number;
  user_id: number;
  media_url: string;
  media_type: 'image' | 'video' | 'IMAGE' | 'VIDEO';
  caption?: string;
  views_count: number;
  expires_at: string;
  created_at: string;
  comments_count: number;
  user?: Partial<User> | null;
}

export interface StoryComment {
  id: number;
  story_id: number;
  user_id: number;
  content: string;
  created_at: string;
  user?: Partial<User> | null;
}

export interface Conversation {
  id: number;
  type: 'DIRECT' | 'GROUP';
  name?: string;
  avatar_url?: string;
  created_by?: number;
  last_message_id?: number;
  last_message_at?: string;
  created_at: string;
}

export interface ConversationMember {
  conversation_id: number;
  user_id: number;
  role: 'ADMIN' | 'MEMBER';
  joined_at: string;
  left_at?: string | null;
}

export interface MessageMedia {
  id: number;
  message_id: number;
  media_type: 'IMAGE' | 'VIDEO' | 'AUDIO' | 'FILE';
  media_url: string;
  thumbnail_url?: string;
  file_name?: string;
  file_size?: number;
  mime_type?: string;
  duration?: number;
  sort_order: number;
  created_at: string;
}

export interface Message {
  id: number;
  conversation_id: number;
  sender_id: number;
  message_type: 'TEXT' | 'IMAGE' | 'VIDEO' | 'AUDIO' | 'VOICE' | 'FILE' | 'SYSTEM' | 'CALL';
  message_text?: string;
  reply_to_message_id?: number | null;
  status: 'SENT' | 'DELIVERED' | 'READ';
  is_deleted: boolean;
  delivered_at?: string;
  read_at?: string;
  media_url?: string;
  media_urls?: string[];
  media_type?: string;
  audio_duration?: number;
  created_at: string;
  sender?: Partial<User> | null;
}

export interface Notification {
  id: number;
  user_id: number;
  actor_user_id?: number | null;
  type: 'LIKE' | 'COMMENT' | 'FOLLOW' | 'FRIEND_REQUEST' | 'FRIEND_ACCEPTED' | 'MESSAGE' | 'ORDER' | 'VERIFICATION' | 'SELLER_STATUS' | 'CALL';
  entity_type?: 'POST' | 'COMMENT' | 'USER' | 'CONVERSATION' | 'ORDER' | 'VERIFICATION' | 'PRODUCT' | 'PAGE';
  entity_id?: number;
  title: string;
  message: string;
  is_read: boolean;
  created_at: string;
  actor?: Partial<User> | null;
}

export interface SellerPackage {
  id: number;
  name: string;
  description: string;
  price: number;
  currency: string;
  products_limit: number;
  free_boosts_count: number;
  commission_rate_percent: number;
  duration_days: number;
  badge_included: boolean;
  is_active: boolean;
  created_at: string;
}

export interface Seller {
  id: number;
  user_id: number;
  business_name: string;
  business_category: string;
  business_description?: string;
  physical_address?: string;
  registration_number?: string;
  mpesa_till_number?: string;
  mpesa_paybill_number?: string;
  mpesa_account_number?: string;
  mpesa_phone_number?: string;
  bank_name?: string;
  bank_account_number?: string;
  bank_account_name?: string;
  package_id?: number;
  products_limit: number;
  boost_credits: number;
  verification_status: 'PENDING' | 'APPROVED' | 'REJECTED' | 'SUSPENDED';
  rating_average: number;
  rating_count: number;
  created_at: string;
  updated_at: string;
}

export interface ProductMedia {
  id: number;
  product_id: number;
  media_type: 'IMAGE' | 'VIDEO';
  media_url: string;
  thumbnail_url?: string;
  sort_order: number;
  created_at: string;
}

export interface Product {
  id: number;
  seller_user_id: number;
  business_page_id?: number | null;
  title: string;
  description: string;
  price: number;
  currency: string;
  category: string;
  stock_quantity: number;
  location?: string;
  delivery_options?: string;
  views_count: number;
  orders_count: number;
  is_active: boolean;
  is_featured: boolean;
  boost_expires_at?: string | null;
  created_at: string;
  updated_at: string;
  images?: string[];
  media?: ProductMedia[];
  seller?: Partial<User> | null;
  seller_info?: Partial<Seller> | null;
}

export interface OrderItem {
  id: number;
  order_id: number;
  product_id: number;
  product_title: string;
  quantity: number;
  unit_price: number;
  subtotal: number;
  created_at: string;
}

export interface Order {
  id: number;
  order_number: string;
  buyer_user_id: number;
  seller_user_id: number;
  subtotal: number;
  delivery_fee: number;
  total_amount: number;
  currency: string;
  delivery_address: string;
  delivery_phone: string;
  delivery_notes?: string;
  payment_status: 'UNPAID' | 'PENDING' | 'PAID' | 'FAILED' | 'REFUNDED' | 'PARTIALLY_REFUNDED';
  order_status: 'PENDING' | 'CONFIRMED' | 'PROCESSING' | 'READY' | 'SHIPPED' | 'DELIVERED' | 'COMPLETED' | 'CANCELLED';
  created_at: string;
  updated_at: string;
  items?: OrderItem[];
  product?: Partial<Product> | null;
  buyer?: Partial<User> | null;
  seller?: Partial<User> | null;
}

export interface Payment {
  id: number;
  order_id?: number | null;
  payment_for: 'ORDER' | 'SELLER_REGISTRATION' | 'SELLER_PACKAGE' | 'VERIFICATION_BADGE' | 'PRODUCT_BOOST';
  reference_id?: number;
  provider: 'MPESA' | 'BANK' | 'BINANCE' | 'CARD' | 'CASH' | 'OTHER';
  method?: string;
  transaction_reference: string;
  amount: number;
  currency: string;
  status: 'PENDING' | 'SUCCESS' | 'FAILED' | 'CANCELLED' | 'REFUNDED';
  provider_response?: any;
  paid_at?: string;
  created_at: string;
}

export interface VerificationPlan {
  id: number;
  name: string;
  description: string;
  price: number;
  currency: string;
  duration_days: number;
  badge_icon?: string;
  is_active: boolean;
  created_at: string;
}

export interface VerificationRequest {
  id: number;
  user_id: number;
  plan_id: number;
  amount: number;
  currency: string;
  status: 'PENDING_PAYMENT' | 'PAID' | 'UNDER_REVIEW' | 'APPROVED' | 'REJECTED' | 'EXPIRED' | 'CANCELLED';
  identity_name?: string;
  identity_document_type?: string;
  identity_document_url?: string;
  rejection_reason?: string;
  reviewed_by?: number;
  reviewed_at?: string;
  created_at: string;
  updated_at: string;
  plan?: VerificationPlan;
  user?: Partial<User>;
}

export interface Report {
  id: number;
  reporter_user_id: number;
  target_type: 'POST' | 'COMMENT' | 'USER' | 'PRODUCT' | 'SELLER' | 'MESSAGE' | 'PAGE';
  target_id: number;
  reason: string;
  details?: string;
  status: 'PENDING' | 'UNDER_REVIEW' | 'DISMISSED' | 'ACTION_TAKEN';
  reviewed_by?: number;
  reviewed_at?: string;
  created_at: string;
}

export interface AuditLog {
  id: number;
  actor_user_id?: number | null;
  action: string;
  target_type?: string;
  target_id?: number;
  ip_address?: string;
  metadata?: any;
  created_at: string;
}

export interface MetaAd {
  id: number;
  campaign_name: string;
  title: string;
  description: string;
  media_url: string;
  cta_url: string;
  cta_text: string;
  placement: 'FEED' | 'STORY' | 'MARKETPLACE' | 'SIDEBAR';
  cpm_rate_usd: number;
  cpc_rate_usd: number;
  impressions_count: number;
  clicks_count: number;
  total_revenue_usd: number;
  is_active: boolean;
  created_at: string;
}

export interface CallSession {
  id: string;
  caller_id: number;
  receiver_id: number;
  call_type: 'AUDIO' | 'VIDEO';
  status: 'RINGING' | 'ACCEPTED' | 'DECLINED' | 'MISSED' | 'ENDED';
  started_at: string;
  ended_at?: string;
  duration_seconds?: number;
}

export interface OtpRecord {
  email: string;
  otp: string;
  purpose: 'REGISTRATION' | 'PASSWORD_RESET' | 'LOGIN' | 'TRANSACTION';
  expires_at: string;
  created_at: string;
  is_verified: boolean;
}

export interface EmailLog {
  id: number;
  to_email: string;
  subject: string;
  html_body: string;
  category: 'OTP' | 'NOTIFICATION' | 'ORDER' | 'VERIFICATION' | 'SELLER';
  status: 'SENT' | 'QUEUED' | 'FAILED';
  sent_at: string;
}
