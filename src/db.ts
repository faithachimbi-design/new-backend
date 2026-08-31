import bcrypt from 'bcryptjs';
import {
  User,
  UserProfile,
  UserPrivacy,
  UserSession,
  Post,
  PostMedia,
  PostReaction,
  Comment,
  Like,
  SavedPost,
  Story,
  StoryComment,
  Conversation,
  ConversationMember,
  Message,
  Notification,
  Follow,
  Friendship,
  Block,
  BusinessPage,
  Seller,
  SellerPackage,
  Product,
  ProductMedia,
  Order,
  OrderItem,
  Payment,
  VerificationPlan,
  VerificationRequest,
  Report,
  AuditLog,
  MetaAd,
  CallSession,
  OtpRecord,
  EmailLog,
} from './types.js';

class InMemoryDB {
  public users: Map<number, User> = new Map();
  public profiles: Map<number, UserProfile> = new Map();
  public privacies: Map<number, UserPrivacy> = new Map();
  public userSessions: Map<number, UserSession> = new Map();
  public posts: Map<number, Post> = new Map();
  public postMedia: Map<number, PostMedia[]> = new Map();
  public postReactions: Map<number, PostReaction> = new Map();
  public comments: Map<number, Comment> = new Map();
  public likes: Map<number, Like> = new Map();
  public savedPosts: Map<number, SavedPost> = new Map();
  public stories: Map<number, Story> = new Map();
  public storyComments: Map<number, StoryComment> = new Map();
  public conversations: Map<number, Conversation> = new Map();
  public conversationMembers: ConversationMember[] = [];
  public messages: Map<number, Message> = new Map();
  public notifications: Map<number, Notification> = new Map();
  public follows: Follow[] = [];
  public friendships: Map<number, Friendship> = new Map();
  public blocks: Map<number, Block> = new Map();
  public businessPages: Map<number, BusinessPage> = new Map();
  public sellerPackages: Map<number, SellerPackage> = new Map();
  public sellers: Map<number, Seller> = new Map();
  public products: Map<number, Product> = new Map();
  public productMedia: Map<number, ProductMedia[]> = new Map();
  public orders: Map<number, Order> = new Map();
  public orderItems: Map<number, OrderItem[]> = new Map();
  public payments: Map<number, Payment> = new Map();
  public verificationPlans: Map<number, VerificationPlan> = new Map();
  public verificationRequests: Map<number, VerificationRequest> = new Map();
  public reports: Map<number, Report> = new Map();
  public auditLogs: Map<number, AuditLog> = new Map();
  public metaAds: Map<number, MetaAd> = new Map();
  public calls: Map<string, CallSession> = new Map();
  public otps: Map<string, OtpRecord> = new Map();
  public emailLogs: Map<number, EmailLog> = new Map();

  // Sequences
  private userSeq = 1;
  private postSeq = 1;
  private mediaSeq = 1;
  private commentSeq = 1;
  private likeSeq = 1;
  private reactionSeq = 1;
  private savedPostSeq = 1;
  private storySeq = 1;
  private storyCommentSeq = 1;
  private convSeq = 1;
  private msgSeq = 1;
  private notifSeq = 1;
  private friendSeq = 1;
  private blockSeq = 1;
  private pageSeq = 1;
  private packageSeq = 1;
  private sellerSeq = 1;
  private productSeq = 1;
  private orderSeq = 1;
  private paymentSeq = 1;
  private planSeq = 1;
  private vReqSeq = 1;
  private reportSeq = 1;
  private auditSeq = 1;
  private metaAdSeq = 1;
  private emailLogSeq = 1;

  constructor() {
    this.seedInitialData();
  }

  public nextUserId = () => this.userSeq++;
  public nextPostId = () => this.postSeq++;
  public nextMediaId = () => this.mediaSeq++;
  public nextCommentId = () => this.commentSeq++;
  public nextLikeId = () => this.likeSeq++;
  public nextReactionId = () => this.reactionSeq++;
  public nextSavedPostId = () => this.savedPostSeq++;
  public nextStoryId = () => this.storySeq++;
  public nextStoryCommentId = () => this.storyCommentSeq++;
  public nextConvId = () => this.convSeq++;
  public nextMsgId = () => this.msgSeq++;
  public nextNotifId = () => this.notifSeq++;
  public nextFriendId = () => this.friendSeq++;
  public nextBlockId = () => this.blockSeq++;
  public nextPageId = () => this.pageSeq++;
  public nextPackageId = () => this.packageSeq++;
  public nextSellerId = () => this.sellerSeq++;
  public nextProductId = () => this.productSeq++;
  public nextOrderId = () => this.orderSeq++;
  public nextPaymentId = () => this.paymentSeq++;
  public nextPlanId = () => this.planSeq++;
  public nextVReqId = () => this.vReqSeq++;
  public nextReportId = () => this.reportSeq++;
  public nextAuditId = () => this.auditSeq++;
  public nextMetaAdId = () => this.metaAdSeq++;
  public nextEmailLogId = () => this.emailLogSeq++;

  private seedInitialData() {
    const passwordHash = bcrypt.hashSync('Password123!', 10);
    const now = new Date().toISOString();

    // -------------------------------------------------------------
    // 1. Verification Plans (Blue & Gold Badges)
    // -------------------------------------------------------------
    const plan1Id = this.nextPlanId();
    this.verificationPlans.set(plan1Id, {
      id: plan1Id,
      name: 'Creator Verification Badge (Blue)',
      description: 'Official verified identity badge, priority feed ranking, verified story border & protection.',
      price: 499.00,
      currency: 'KES',
      duration_days: 30,
      badge_icon: 'badge-blue',
      is_active: true,
      created_at: now,
    });

    const plan2Id = this.nextPlanId();
    this.verificationPlans.set(plan2Id, {
      id: plan2Id,
      name: 'Annual VIP Verification (Gold)',
      description: 'Golden verified badge, search highlight, boosted reach, direct phone support.',
      price: 4999.00,
      currency: 'KES',
      duration_days: 365,
      badge_icon: 'badge-gold',
      is_active: true,
      created_at: now,
    });

    const plan3Id = this.nextPlanId();
    this.verificationPlans.set(plan3Id, {
      id: plan3Id,
      name: 'Business Official Badge',
      description: 'Dedicated enterprise badge for certified companies, brands & agencies.',
      price: 9999.00,
      currency: 'KES',
      duration_days: 365,
      badge_icon: 'badge-business',
      is_active: true,
      created_at: now,
    });

    // -------------------------------------------------------------
    // 2. Seller Packages
    // -------------------------------------------------------------
    const pkgStarterId = this.nextPackageId();
    this.sellerPackages.set(pkgStarterId, {
      id: pkgStarterId,
      name: 'Starter Merchant',
      description: 'Up to 10 products listing, standard marketplace placement, M-Pesa + Card payments.',
      price: 1000.00,
      currency: 'KES',
      products_limit: 10,
      free_boosts_count: 1,
      commission_rate_percent: 5.0,
      duration_days: 30,
      badge_included: false,
      is_active: true,
      created_at: now,
    });

    const pkgGrowthId = this.nextPackageId();
    this.sellerPackages.set(pkgGrowthId, {
      id: pkgGrowthId,
      name: 'Growth Seller Pro',
      description: 'Up to 50 active products, 3 free monthly boosts, seller badge, analytics.',
      price: 3500.00,
      currency: 'KES',
      products_limit: 50,
      free_boosts_count: 3,
      commission_rate_percent: 3.5,
      duration_days: 30,
      badge_included: true,
      is_active: true,
      created_at: now,
    });

    const pkgEnterpriseId = this.nextPackageId();
    this.sellerPackages.set(pkgEnterpriseId, {
      id: pkgEnterpriseId,
      name: 'Enterprise Megastore',
      description: 'Unlimited products, 10 monthly boosts, 0% platform commission, priority SEO.',
      price: 8000.00,
      currency: 'KES',
      products_limit: 9999,
      free_boosts_count: 10,
      commission_rate_percent: 1.5,
      duration_days: 30,
      badge_included: true,
      is_active: true,
      created_at: now,
    });

    // -------------------------------------------------------------
    // 3. Meta Ads Monetization Initial Campaign
    // -------------------------------------------------------------
    const ad1Id = this.nextMetaAdId();
    this.metaAds.set(ad1Id, {
      id: ad1Id,
      campaign_name: 'Meta Audience Network - Kenya Tech Gear',
      title: 'Upgrade Your Workspace with Top Tech Deals',
      description: 'Exclusive 35% discount on wireless keyboards, 4K monitors, and fast chargers.',
      media_url: 'https://images.unsplash.com/photo-1593642632823-8f785ba67e45?w=800&auto=format&fit=crop&q=80',
      cta_url: 'https://meta.com/ads/tech-gear',
      cta_text: 'Shop Now',
      placement: 'FEED',
      cpm_rate_usd: 2.85,
      cpc_rate_usd: 0.35,
      impressions_count: 12450,
      clicks_count: 642,
      total_revenue_usd: 259.98,
      is_active: true,
      created_at: now,
    });

    // -------------------------------------------------------------
    // 4. Initial Users Matching SQL Dump
    // -------------------------------------------------------------
    // User 1 (from SQL dump: testuser / admin@connecta.com)
    const user1Id = 1;
    this.userSeq = 2;
    const user1: User = {
      id: user1Id,
      username: 'testuser',
      name: 'Fixed User',
      email: 'admin@connecta.com',
      phone: '+254712345678',
      password_hash: passwordHash,
      account_type: 'REGULAR',
      status: 'ACTIVE',
      avatar_url: 'https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400&auto=format&fit=crop&q=80',
      is_email_verified: true,
      is_phone_verified: true,
      is_identity_verified: true,
      verification_status: 'VERIFIED',
      verified_at: now,
      posts_count: 8,
      followers_count: 140,
      following_count: 65,
      friends_count: 42,
      created_at: '2026-08-26T23:48:26.000Z',
      updated_at: now,
    };
    this.users.set(user1Id, user1);
    this.profiles.set(user1Id, {
      user_id: user1Id,
      bio: 'Profile is finally working! 🎉 Exploring social networks & digital commerce.',
      location: 'Nairobi, Kenya',
      website: 'https://connecta.com',
      created_at: '2026-08-26T23:48:26.000Z',
      updated_at: now,
    });
    this.privacies.set(user1Id, {
      user_id: user1Id,
      profile_visibility: 'PUBLIC',
      message_permission: 'EVERYONE',
      friend_request_permission: 'EVERYONE',
      show_email: false,
      show_phone: false,
      show_last_seen: true,
    });

    // User 2 (from SQL dump: user2 / user2@example.com)
    const user2Id = 2;
    this.userSeq = 3;
    const user2: User = {
      id: user2Id,
      username: 'user2',
      name: 'User Two',
      email: 'user2@example.com',
      phone: '+254700000002',
      password_hash: passwordHash,
      account_type: 'REGULAR',
      status: 'ACTIVE',
      avatar_url: 'https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400&auto=format&fit=crop&q=80',
      is_email_verified: true,
      is_phone_verified: false,
      is_identity_verified: false,
      verification_status: 'NONE',
      posts_count: 2,
      followers_count: 24,
      following_count: 18,
      friends_count: 12,
      created_at: '2026-08-27T00:07:44.000Z',
      updated_at: now,
    };
    this.users.set(user2Id, user2);
    this.profiles.set(user2Id, {
      user_id: user2Id,
      bio: 'Digital nomad & electronics enthusiast.',
      created_at: '2026-08-27T00:07:44.000Z',
      updated_at: now,
    });
    this.privacies.set(user2Id, {
      user_id: user2Id,
      profile_visibility: 'PUBLIC',
      message_permission: 'EVERYONE',
      friend_request_permission: 'EVERYONE',
      show_email: true,
      show_phone: false,
      show_last_seen: true,
    });

    // User 3 (Faith Achimbi)
    const faithId = this.nextUserId();
    const faithUser: User = {
      id: faithId,
      username: 'faith_dev',
      name: 'Faith Achimbi',
      email: 'faithachimbi@gmail.com',
      phone: '+254799887766',
      password_hash: passwordHash,
      account_type: 'SELLER',
      status: 'ACTIVE',
      avatar_url: 'https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=400&auto=format&fit=crop&q=80',
      cover_url: 'https://images.unsplash.com/photo-1579546929518-9e396f3cc809?w=1200&auto=format&fit=crop&q=80',
      is_email_verified: true,
      is_phone_verified: true,
      is_identity_verified: true,
      verification_status: 'VERIFIED',
      verified_at: now,
      posts_count: 6,
      followers_count: 520,
      following_count: 210,
      friends_count: 140,
      created_at: now,
      updated_at: now,
    };
    this.users.set(faithId, faithUser);
    this.profiles.set(faithId, {
      user_id: faithId,
      bio: 'Full Stack Engineer & Merchant Lead. Creating seamless connected software.',
      education: 'University of Nairobi',
      work: 'Lead Engineer @ Connecta',
      location: 'Nairobi, Kenya',
      website: 'https://connecta.app',
      interests: 'TypeScript, Go, React, Distributed Systems, FinTech',
      created_at: now,
      updated_at: now,
    });
    this.privacies.set(faithId, {
      user_id: faithId,
      profile_visibility: 'PUBLIC',
      message_permission: 'EVERYONE',
      friend_request_permission: 'EVERYONE',
      show_email: true,
      show_phone: true,
      show_last_seen: true,
    });

    // -------------------------------------------------------------
    // 5. Active Seller Profile for Faith
    // -------------------------------------------------------------
    const sellerId = this.nextSellerId();
    this.sellers.set(sellerId, {
      id: sellerId,
      user_id: faithId,
      business_name: 'Faith Handmade Studio & Tech Gear',
      business_category: 'Electronics & Crafts',
      business_description: 'Authentic African crafts, premium desk accessories and developer merchandise.',
      physical_address: 'Kilimani, Nairobi, Kenya',
      registration_number: 'BN/2026/98214',
      mpesa_till_number: '9845210',
      mpesa_paybill_number: '522522',
      mpesa_account_number: '1288492049',
      mpesa_phone_number: '+254799887766',
      bank_name: 'Equity Bank Kenya',
      bank_account_number: '0180293847291',
      bank_account_name: 'Faith Achimbi Studio',
      package_id: pkgGrowthId,
      products_limit: 50,
      boost_credits: 3,
      verification_status: 'APPROVED',
      rating_average: 4.95,
      rating_count: 38,
      created_at: now,
      updated_at: now,
    });

    // -------------------------------------------------------------
    // 6. Business Pages
    // -------------------------------------------------------------
    const pageId = this.nextPageId();
    this.businessPages.set(pageId, {
      id: pageId,
      owner_user_id: faithId,
      name: 'Connecta Official Store',
      username: 'connecta_official',
      description: 'Official hardware and verified tech accessories for modern creators.',
      category: 'Electronics & Gadgets',
      logo_url: 'https://images.unsplash.com/photo-1563770660941-20978e870e26?w=400&auto=format&fit=crop&q=80',
      cover_url: 'https://images.unsplash.com/photo-1451187580459-43490279c0fa?w=1200&auto=format&fit=crop&q=80',
      location: 'Nairobi, Kenya',
      phone: '+254799887766',
      website: 'https://connecta.app/store',
      followers_count: 1420,
      is_verified: true,
      is_active: true,
      created_at: now,
    });

    // -------------------------------------------------------------
    // 7. Products & Boosting
    // -------------------------------------------------------------
    const prod1Id = this.nextProductId();
    const boostExpires = new Date(Date.now() + 7 * 24 * 60 * 60 * 1000).toISOString();
    this.products.set(prod1Id, {
      id: prod1Id,
      seller_user_id: faithId,
      business_page_id: pageId,
      title: 'Mechanical Ergonomic Keyboard (Wireless RGB)',
      description: 'Hot-swappable tactile mechanical keyboard with Mac & Windows support, braided USB-C cable.',
      price: 8500.00,
      currency: 'KES',
      category: 'Electronics',
      stock_quantity: 24,
      location: 'Nairobi CBD / Deliveries Nationwide',
      delivery_options: 'Same-day courier within Nairobi, 24h across Kenya',
      views_count: 654,
      orders_count: 18,
      is_active: true,
      is_featured: true,
      boost_expires_at: boostExpires,
      created_at: now,
      updated_at: now,
      images: [
        'https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=800&auto=format&fit=crop&q=80',
        'https://images.unsplash.com/photo-1618384887929-16ec33fab9ef?w=800&auto=format&fit=crop&q=80',
      ],
    });

    const prod2Id = this.nextProductId();
    this.products.set(prod2Id, {
      id: prod2Id,
      seller_user_id: faithId,
      business_page_id: pageId,
      title: 'Handcrafted Kenyan Beaded Leather Bag',
      description: 'Authentic pure leather artisan tote bag with traditional vibrant Maasai beadwork pattern.',
      price: 4200.00,
      currency: 'KES',
      category: 'Fashion & Crafts',
      stock_quantity: 12,
      location: 'Kilimani, Nairobi',
      delivery_options: 'Doorstep Delivery Available',
      views_count: 312,
      orders_count: 9,
      is_active: true,
      is_featured: false,
      boost_expires_at: null,
      created_at: now,
      updated_at: now,
      images: [
        'https://images.unsplash.com/photo-1590874103328-eac38a683ce7?w=800&auto=format&fit=crop&q=80',
      ],
    });

    // -------------------------------------------------------------
    // 8. Posts matching SQL dump
    // -------------------------------------------------------------
    const samplePosts = [
      { id: 1, user_id: 1, content: 'Hello Connecta! This is my first post 🚀', visibility: 'PUBLIC', likes_count: 4, comments_count: 2 },
      { id: 2, user_id: 1, content: 'Test post for comments and likes! 🎉 Enjoying the new full-stack setup.', visibility: 'PUBLIC', likes_count: 6, comments_count: 1 },
      { id: 3, user_id: 1, content: 'Exploring the new multi-gateway marketplace with M-Pesa, Card and Binance support! 💳📱', visibility: 'PUBLIC', likes_count: 8, comments_count: 3 },
      { id: 4, user_id: faithId, content: 'Just listed our new mechanical keyboards on the Connecta Marketplace! Check them out with instant M-Pesa STK push checkout 🔥', visibility: 'PUBLIC', likes_count: 14, comments_count: 5, tagged_user_ids: [1, 2] },
    ];

    for (const sp of samplePosts) {
      const pId = sp.id;
      if (pId >= this.postSeq) this.postSeq = pId + 1;
      this.posts.set(pId, {
        id: pId,
        user_id: sp.user_id,
        business_page_id: null,
        post_type: 'TEXT',
        content: sp.content,
        visibility: sp.visibility as any,
        likes_count: sp.likes_count,
        comments_count: sp.comments_count,
        shares_count: 2,
        views_count: 120,
        is_sponsored: false,
        is_deleted: false,
        tagged_user_ids: (sp as any).tagged_user_ids || [],
        created_at: now,
        updated_at: now,
      });
    }

    // -------------------------------------------------------------
    // 9. Friendships & Follows
    // -------------------------------------------------------------
    this.friendships.set(this.nextFriendId(), {
      id: 1,
      requester_id: user1Id,
      addressee_id: faithId,
      status: 'ACCEPTED',
      created_at: now,
      updated_at: now,
    });

    let followId = 1;
    this.follows.push({ id: followId++, follower_id: user1Id, following_id: faithId, created_at: now });
    this.follows.push({ id: followId++, follower_id: user2Id, following_id: faithId, created_at: now });
    this.follows.push({ id: followId++, follower_id: faithId, following_id: user1Id, created_at: now });

    // -------------------------------------------------------------
    // 10. Stories matching SQL dump
    // -------------------------------------------------------------
    const storyExpires = new Date(Date.now() + 20 * 60 * 60 * 1000).toISOString();
    const st1Id = this.nextStoryId();
    this.stories.set(st1Id, {
      id: st1Id,
      user_id: 1,
      media_url: 'https://images.unsplash.com/photo-1507525428034-b723cf961d3e?w=800&auto=format&fit=crop&q=80',
      media_type: 'image',
      caption: 'Sunset vibes at the coast 🌅',
      views_count: 48,
      expires_at: storyExpires,
      created_at: now,
      comments_count: 2,
    });

    this.storyComments.set(this.nextStoryCommentId(), {
      id: 1,
      story_id: st1Id,
      user_id: faithId,
      content: 'Nice story! 🔥 Amazing colors!',
      created_at: now,
    });

    // -------------------------------------------------------------
    // 11. Conversations & Messages
    // -------------------------------------------------------------
    const convId = 1;
    this.convSeq = 2;
    this.conversations.set(convId, {
      id: convId,
      type: 'DIRECT',
      created_by: 1,
      last_message_at: now,
      created_at: '2026-08-27T03:25:03.000Z',
    });

    this.conversationMembers.push(
      { conversation_id: convId, user_id: 1, role: 'ADMIN', joined_at: now },
      { conversation_id: convId, user_id: faithId, role: 'MEMBER', joined_at: now },
      { conversation_id: convId, user_id: 2, role: 'MEMBER', joined_at: now }
    );

    const m1Id = this.nextMsgId();
    this.messages.set(m1Id, {
      id: m1Id,
      conversation_id: convId,
      sender_id: faithId,
      message_type: 'TEXT',
      message_text: 'Hello team! The new audio/video calls and voice notes are live 🎙️📹',
      status: 'READ',
      is_deleted: false,
      created_at: now,
    });
  }
}

export const db = new InMemoryDB();
