export function renderApiExplorerHtml(): string {
  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Connecta - Facebook-Style Social & Multi-Gateway Marketplace</title>
  <script src="https://cdn.tailwindcss.com"></script>
  <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
  <style>
    @import url('https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;500;600;700;800&family=Outfit:wght@500;600;700;800&display=swap');
    body {
      font-family: 'Plus Jakarta Sans', sans-serif;
      background-color: #0b0f19;
      color: #f1f5f9;
    }
    h1, h2, h3, .font-heading {
      font-family: 'Outfit', sans-serif;
    }
    .scrollbar-thin::-webkit-scrollbar {
      width: 6px;
      height: 6px;
    }
    .scrollbar-thin::-webkit-scrollbar-thumb {
      background: #334155;
      border-radius: 9999px;
    }
    .glass-card {
      background: rgba(17, 24, 39, 0.85);
      backdrop-filter: blur(12px);
      border: 1px solid rgba(255, 255, 255, 0.08);
    }
    .badge-verified {
      background: linear-gradient(135deg, #0284c7, #2563eb);
    }
    .badge-gold {
      background: linear-gradient(135deg, #eab308, #ca8a04);
    }
  </style>
</head>
<body class="min-h-screen flex flex-col antialiased">
  <!-- Top Navigation Bar -->
  <header class="sticky top-0 z-50 glass-card border-b border-slate-800 px-4 lg:px-8 py-3 flex items-center justify-between shadow-xl">
    <div class="flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-gradient-to-tr from-blue-600 to-indigo-600 flex items-center justify-center text-white text-xl font-extrabold shadow-lg shadow-blue-500/20">
        C
      </div>
      <div>
        <div class="flex items-center gap-2">
          <span class="font-heading font-extrabold text-xl tracking-tight text-white">Connecta</span>
          <span class="text-[10px] px-2 py-0.5 rounded-full font-bold bg-blue-500/20 text-blue-400 border border-blue-500/30">v2.0 Full-Stack</span>
        </div>
        <p class="text-xs text-slate-400">Social Network & Multi-Gateway Marketplace</p>
      </div>
    </div>

    <!-- Active Persona Quick Switcher -->
    <div class="flex items-center gap-2 md:gap-4">
      <div class="hidden sm:flex items-center gap-2 bg-slate-900/90 border border-slate-800 rounded-xl p-1.5 text-xs">
        <span class="text-slate-400 px-2 font-medium">Logged in as:</span>
        <button id="btn-user-faith" onclick="switchUser('faith')" class="px-3 py-1.5 rounded-lg font-semibold transition bg-blue-600 text-white shadow-md">
          👩 Faith (Seller Pro & Verified)
        </button>
        <button id="btn-user-admin" onclick="switchUser('admin')" class="px-3 py-1.5 rounded-lg font-semibold transition text-slate-300 hover:bg-slate-800">
          🛡️ Admin (User 1)
        </button>
        <button id="btn-user-user2" onclick="switchUser('user2')" class="px-3 py-1.5 rounded-lg font-semibold transition text-slate-300 hover:bg-slate-800">
          👤 User Two (Regular)
        </button>
      </div>

      <!-- WebSocket Real-Time Status Indicator -->
      <div class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-slate-900 border border-slate-800 text-xs">
        <span id="ws-indicator" class="w-2.5 h-2.5 rounded-full bg-emerald-500 animate-pulse"></span>
        <span id="ws-status-text" class="text-emerald-400 font-medium">WS Live</span>
      </div>
    </div>
  </header>

  <!-- Main Container -->
  <main class="flex-1 max-w-7xl w-full mx-auto p-4 lg:p-6 grid grid-cols-1 lg:grid-cols-12 gap-6">

    <!-- Left Navigation & Tab Bar (3 Cols) -->
    <div class="lg:col-span-3 space-y-4">
      <div class="glass-card rounded-2xl p-4 shadow-lg">
        <!-- Active User Profile Card -->
        <div class="flex items-center gap-3 p-3 bg-slate-900/60 rounded-xl border border-slate-800/80 mb-4">
          <div class="relative">
            <img id="cur-user-avatar" src="https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=400" class="w-12 h-12 rounded-full object-cover border-2 border-blue-500" alt="Avatar">
            <span id="cur-user-verified-badge" class="absolute -bottom-1 -right-1 w-5 h-5 rounded-full bg-blue-600 text-white flex items-center justify-center text-[10px] font-bold border border-slate-900">
              <i class="fa-solid fa-check"></i>
            </span>
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-1.5">
              <h4 id="cur-user-name" class="font-bold text-sm text-white truncate">Faith Achimbi</h4>
            </div>
            <p id="cur-user-email" class="text-xs text-slate-400 truncate">faithachimbi@gmail.com</p>
            <span id="cur-user-role" class="inline-block mt-1 text-[10px] uppercase tracking-wider px-2 py-0.5 rounded font-extrabold bg-emerald-500/20 text-emerald-400 border border-emerald-500/30">SELLER PRO</span>
          </div>
        </div>

        <!-- Navigation Buttons -->
        <nav class="space-y-1 text-sm font-medium">
          <button onclick="setTab('feed')" id="tab-btn-feed" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition bg-blue-600/20 text-blue-400 border border-blue-500/30 font-semibold">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-newspaper text-blue-400 w-5 text-center"></i>
              <span>Facebook Social Feed</span>
            </div>
            <span class="text-xs bg-blue-500/30 text-blue-300 px-2 py-0.5 rounded-full">Active</span>
          </button>

          <button onclick="setTab('stories')" id="tab-btn-stories" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition text-slate-300 hover:bg-slate-800/80">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-circle-notch text-pink-400 w-5 text-center"></i>
              <span>24h Stories & Emojis</span>
            </div>
            <span class="text-xs bg-pink-500/20 text-pink-300 px-2 py-0.5 rounded-full">New</span>
          </button>

          <button onclick="setTab('marketplace')" id="tab-btn-marketplace" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition text-slate-300 hover:bg-slate-800/80">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-store text-emerald-400 w-5 text-center"></i>
              <span>Marketplace & Boost</span>
            </div>
            <span class="text-xs bg-emerald-500/20 text-emerald-300 px-2 py-0.5 rounded-full">M-Pesa/Card</span>
          </button>

          <button onclick="setTab('seller')" id="tab-btn-seller" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition text-slate-300 hover:bg-slate-800/80">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-briefcase text-amber-400 w-5 text-center"></i>
              <span>Seller Packages & Studio</span>
            </div>
            <span class="text-xs bg-amber-500/20 text-amber-300 px-2 py-0.5 rounded-full">Paid</span>
          </button>

          <button onclick="setTab('verification')" id="tab-btn-verification" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition text-slate-300 hover:bg-slate-800/80">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-certificate text-sky-400 w-5 text-center"></i>
              <span>Verification Badges</span>
            </div>
            <span class="text-xs bg-sky-500/20 text-sky-300 px-2 py-0.5 rounded-full">Blue/Gold</span>
          </button>

          <button onclick="setTab('meta-ads')" id="tab-btn-meta-ads" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition text-slate-300 hover:bg-slate-800/80">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-bullhorn text-purple-400 w-5 text-center"></i>
              <span>Meta Ads Earnings</span>
            </div>
            <span id="nav-meta-earnings" class="text-xs bg-purple-500/20 text-purple-300 px-2 py-0.5 rounded-full font-bold">$259.98</span>
          </button>

          <button onclick="setTab('calls')" id="tab-btn-calls" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition text-slate-300 hover:bg-slate-800/80">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-video text-teal-400 w-5 text-center"></i>
              <span>Voice Note & Calls</span>
            </div>
            <span class="text-xs bg-teal-500/20 text-teal-300 px-2 py-0.5 rounded-full">WebRTC</span>
          </button>

          <button onclick="setTab('mailer')" id="tab-btn-mailer" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition text-slate-300 hover:bg-slate-800/80">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-envelope text-red-400 w-5 text-center"></i>
              <span>Go-Mailer OTP Center</span>
            </div>
            <span class="text-xs bg-red-500/20 text-red-300 px-2 py-0.5 rounded-full">SMTP</span>
          </button>

          <button onclick="setTab('friends')" id="tab-btn-friends" class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl transition text-slate-300 hover:bg-slate-800/80">
            <div class="flex items-center gap-3">
              <i class="fa-solid fa-user-group text-indigo-400 w-5 text-center"></i>
              <span>Friends, Block & Report</span>
            </div>
          </button>
        </nav>
      </div>

      <!-- Payment Gateways Card -->
      <div class="glass-card rounded-2xl p-4 shadow-lg text-xs space-y-3">
        <h4 class="font-bold text-slate-200 uppercase tracking-wider text-[11px] flex items-center gap-2">
          <i class="fa-solid fa-credit-card text-emerald-400"></i> Integrated Gateways
        </h4>
        <div class="space-y-2">
          <div class="flex items-center justify-between p-2 rounded-lg bg-emerald-950/30 border border-emerald-800/50">
            <span class="font-semibold text-emerald-300 flex items-center gap-1.5"><i class="fa-solid fa-mobile-screen"></i> Safaricom M-Pesa</span>
            <span class="px-1.5 py-0.5 rounded bg-emerald-500/20 text-emerald-300 font-bold">Daraja STK</span>
          </div>
          <div class="flex items-center justify-between p-2 rounded-lg bg-blue-950/30 border border-blue-800/50">
            <span class="font-semibold text-blue-300 flex items-center gap-1.5"><i class="fa-solid fa-credit-card"></i> Visa / Mastercard</span>
            <span class="px-1.5 py-0.5 rounded bg-blue-500/20 text-blue-300 font-bold">Stripe 3DS</span>
          </div>
          <div class="flex items-center justify-between p-2 rounded-lg bg-amber-950/30 border border-amber-800/50">
            <span class="font-semibold text-amber-300 flex items-center gap-1.5"><i class="fa-brands fa-bitcoin"></i> Binance Crypto</span>
            <span class="px-1.5 py-0.5 rounded bg-amber-500/20 text-amber-300 font-bold">USDT QR</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content Stage (6 Cols) -->
    <div class="lg:col-span-6 space-y-6">

      <!-- ============================================================ -->
      <!-- TAB 1: SOCIAL FEED & POSTS -->
      <!-- ============================================================ -->
      <div id="tab-content-feed" class="space-y-6">
        <!-- Post Creator Box -->
        <div class="glass-card rounded-2xl p-4 shadow-xl">
          <div class="flex items-start gap-3">
            <img id="composer-avatar" src="https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=400" class="w-10 h-10 rounded-full object-cover border border-slate-700" alt="Avatar">
            <div class="flex-1">
              <textarea id="post-input-content" rows="3" placeholder="What's on your mind, Faith? Share photos, tag friends, or post reels..." class="w-full bg-slate-900/80 border border-slate-800 rounded-xl p-3 text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500 transition resize-none"></textarea>
              
              <div class="mt-3 flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-800/80">
                <div class="flex items-center gap-1 sm:gap-2 text-slate-400 text-xs">
                  <!-- Add Photo / Media -->
                  <button onclick="addSampleMedia()" class="flex items-center gap-1 px-2.5 py-1.5 rounded-lg hover:bg-slate-800 transition text-emerald-400 hover:text-emerald-300">
                    <i class="fa-solid fa-image"></i> Photo/Video
                  </button>
                  <!-- Tag Friends -->
                  <button onclick="toggleTagFriends()" class="flex items-center gap-1 px-2.5 py-1.5 rounded-lg hover:bg-slate-800 transition text-blue-400 hover:text-blue-300">
                    <i class="fa-solid fa-user-tag"></i> Tag Friends
                  </button>
                  <!-- Emoji Reaction -->
                  <button onclick="insertPostEmoji('🔥')" class="px-2 py-1 rounded hover:bg-slate-800 text-base">🔥</button>
                  <button onclick="insertPostEmoji('🎉')" class="px-2 py-1 rounded hover:bg-slate-800 text-base">🎉</button>
                  <button onclick="insertPostEmoji('🚀')" class="px-2 py-1 rounded hover:bg-slate-800 text-base">🚀</button>
                </div>
                
                <button onclick="createPost()" class="px-5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 font-bold text-sm text-white shadow-lg shadow-blue-600/30 transition flex items-center gap-1.5">
                  <i class="fa-solid fa-paper-plane"></i> Post
                </button>
              </div>

              <!-- Tag Friends Selector Modal / Drawer -->
              <div id="tag-selector" class="hidden mt-3 p-3 bg-slate-900 rounded-xl border border-slate-800 text-xs space-y-2">
                <span class="font-bold text-slate-300">Select Friends to Tag in this Post:</span>
                <div class="flex flex-wrap gap-2">
                  <label class="flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-slate-800 border border-slate-700 cursor-pointer">
                    <input type="checkbox" value="1" class="tag-checkbox rounded bg-slate-900 text-blue-600">
                    <span>🛡️ System Admin</span>
                  </label>
                  <label class="flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-slate-800 border border-slate-700 cursor-pointer">
                    <input type="checkbox" value="2" class="tag-checkbox rounded bg-slate-900 text-blue-600">
                    <span>👤 User Two</span>
                  </label>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Meta Ads Sponsored Feed Banner (Earns Revenue) -->
        <div id="sponsored-feed-banner" class="glass-card rounded-2xl p-4 border border-purple-500/30 bg-purple-950/20 shadow-lg relative overflow-hidden">
          <div class="flex items-center justify-between text-xs text-purple-400 font-bold mb-2">
            <span class="flex items-center gap-1.5"><i class="fa-brands fa-meta"></i> Sponsored • Meta Audience Network</span>
            <span class="px-2 py-0.5 rounded bg-purple-500/20 text-purple-300 border border-purple-500/30 text-[10px]">CPM Ad</span>
          </div>
          <div class="flex items-center gap-4">
            <img src="https://images.unsplash.com/photo-1593642632823-8f785ba67e45?w=400" class="w-20 h-20 rounded-xl object-cover border border-purple-500/30" alt="Ad">
            <div class="flex-1 min-w-0">
              <h4 class="font-bold text-sm text-white truncate">Upgrade Your Tech Gear - 35% Off Deals</h4>
              <p class="text-xs text-slate-300 mt-1 line-clamp-2">Exclusive mechanical keyboards, fast chargers, and dual monitors with 24h express shipping.</p>
              <div class="mt-2 flex items-center gap-3">
                <button onclick="clickMetaAd(1)" class="px-3 py-1 bg-purple-600 hover:bg-purple-500 text-white rounded-lg text-xs font-bold transition">
                  Shop Now <i class="fa-solid fa-arrow-up-right-from-square ml-1"></i>
                </button>
                <span class="text-[11px] text-emerald-400 font-semibold"><i class="fa-solid fa-sack-dollar"></i> +$0.35 CPC Platform Earned</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Feed Posts Stream -->
        <div id="feed-posts-container" class="space-y-4">
          <!-- Dynamic posts injected via JavaScript -->
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- TAB 2: 24-HOUR STORIES & EMOJI REACTION PACK -->
      <!-- ============================================================ -->
      <div id="tab-content-stories" class="hidden space-y-6">
        <div class="glass-card rounded-2xl p-5 shadow-xl space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="font-heading font-extrabold text-lg text-white">24-Hour Stories</h3>
              <p class="text-xs text-slate-400">Share ephemeral moments, reply with instant emoji reaction packs</p>
            </div>
            <button onclick="openStoryCreator()" class="px-4 py-2 bg-gradient-to-r from-pink-600 to-rose-600 hover:from-pink-500 hover:to-rose-500 text-white rounded-xl text-xs font-bold shadow-lg shadow-pink-500/20 transition">
              <i class="fa-solid fa-plus mr-1"></i> Add Story
            </button>
          </div>

          <!-- Active Stories Carousel -->
          <div id="stories-stream" class="grid grid-cols-2 sm:grid-cols-3 gap-3">
            <!-- Dynamic Stories injected via JS -->
          </div>

          <!-- Emoji Pack Showcase -->
          <div class="p-4 rounded-xl bg-slate-900/80 border border-slate-800 space-y-2">
            <span class="font-bold text-xs text-slate-300">Facebook Story Emoji Reaction Pack:</span>
            <div class="flex flex-wrap gap-2 text-2xl" id="emoji-pack-list">
              <!-- Emojis -->
            </div>
          </div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- TAB 3: MARKETPLACE & PRODUCT BOOSTING -->
      <!-- ============================================================ -->
      <div id="tab-content-marketplace" class="hidden space-y-6">
        <div class="glass-card rounded-2xl p-5 shadow-xl space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h3 class="font-heading font-extrabold text-lg text-white flex items-center gap-2">
                Connecta Marketplace
                <span class="text-xs font-bold px-2 py-0.5 rounded-full bg-emerald-500/20 text-emerald-400 border border-emerald-500/30">M-Pesa / Card / Binance</span>
              </h3>
              <p class="text-xs text-slate-400">Boosted & verified merchant products appear first in search rankings</p>
            </div>
            <div class="flex items-center gap-2">
              <button onclick="filterMarketplace('ALL')" class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-blue-600 text-white">All</button>
              <button onclick="filterMarketplace('Electronics')" class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-slate-800 text-slate-300 hover:bg-slate-700">Tech</button>
              <button onclick="filterMarketplace('Fashion & Crafts')" class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-slate-800 text-slate-300 hover:bg-slate-700">Fashion</button>
            </div>
          </div>

          <!-- Products Grid -->
          <div id="marketplace-products-grid" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <!-- Dynamic Products injected here -->
          </div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- TAB 4: SELLER PACKAGES & MERCHANT STUDIO -->
      <!-- ============================================================ -->
      <div id="tab-content-seller" class="hidden space-y-6">
        <div class="glass-card rounded-2xl p-5 shadow-xl space-y-5">
          <div>
            <h3 class="font-heading font-extrabold text-lg text-white">Seller Registration & Subscriptions</h3>
            <p class="text-xs text-slate-400">Must be an existing user before applying. Pay subscription fee via M-Pesa, Card, or Binance.</p>
          </div>

          <!-- Seller Status Indicator -->
          <div id="seller-status-banner" class="p-4 rounded-xl bg-emerald-950/30 border border-emerald-800/50 flex items-center justify-between">
            <div>
              <h4 class="font-bold text-sm text-emerald-300 flex items-center gap-1.5">
                <i class="fa-solid fa-circle-check"></i> Merchant Studio Active
              </h4>
              <p id="seller-status-desc" class="text-xs text-slate-400 mt-0.5">Package: Growth Seller Pro (50 Products Limit • 3 Free Boosts)</p>
            </div>
            <span class="text-xs px-2.5 py-1 rounded-full font-bold bg-emerald-500/20 text-emerald-300 border border-emerald-500/30">APPROVED</span>
          </div>

          <!-- Available Seller Packages -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <!-- Starter -->
            <div class="p-4 rounded-xl bg-slate-900 border border-slate-800 flex flex-col justify-between space-y-3">
              <div>
                <span class="text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded bg-slate-800 text-slate-300">Starter</span>
                <h4 class="font-bold text-white mt-1">Starter Merchant</h4>
                <div class="mt-2 text-xl font-extrabold text-blue-400">KES 1,000 <span class="text-xs font-normal text-slate-400">/mo</span></div>
                <ul class="mt-3 space-y-1.5 text-xs text-slate-300">
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> Up to <strong>10 Products</strong></li>
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> 1 Free Monthly Boost</li>
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> Standard Marketplace</li>
                </ul>
              </div>
              <button onclick="openCheckoutModal('SELLER_PACKAGE', 1, 1000, 'Starter Merchant (10 Products)')" class="w-full py-2 rounded-xl bg-slate-800 hover:bg-blue-600 font-bold text-xs text-white transition">
                Subscribe / Switch
              </button>
            </div>

            <!-- Growth -->
            <div class="p-4 rounded-xl bg-slate-900 border-2 border-blue-500 flex flex-col justify-between space-y-3 relative shadow-lg shadow-blue-500/10">
              <span class="absolute -top-2.5 right-4 text-[10px] font-extrabold uppercase px-2 py-0.5 rounded-full bg-blue-600 text-white">Popular</span>
              <div>
                <span class="text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded bg-blue-500/20 text-blue-300">Growth Pro</span>
                <h4 class="font-bold text-white mt-1">Growth Seller Pro</h4>
                <div class="mt-2 text-xl font-extrabold text-blue-400">KES 3,500 <span class="text-xs font-normal text-slate-400">/mo</span></div>
                <ul class="mt-3 space-y-1.5 text-xs text-slate-300">
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> Up to <strong>50 Products</strong></li>
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> <strong>3 Free Boosts</strong></li>
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> Verified Seller Badge</li>
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> Sales Analytics Studio</li>
                </ul>
              </div>
              <button onclick="openCheckoutModal('SELLER_PACKAGE', 2, 3500, 'Growth Seller Pro (50 Products)')" class="w-full py-2 rounded-xl bg-blue-600 hover:bg-blue-500 font-bold text-xs text-white transition">
                Current Package
              </button>
            </div>

            <!-- Enterprise -->
            <div class="p-4 rounded-xl bg-slate-900 border border-slate-800 flex flex-col justify-between space-y-3">
              <div>
                <span class="text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded bg-amber-500/20 text-amber-300">Enterprise</span>
                <h4 class="font-bold text-white mt-1">Enterprise Store</h4>
                <div class="mt-2 text-xl font-extrabold text-amber-400">KES 8,000 <span class="text-xs font-normal text-slate-400">/mo</span></div>
                <ul class="mt-3 space-y-1.5 text-xs text-slate-300">
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> <strong>Unlimited Products</strong></li>
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> 10 Free Boosts</li>
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> 0% Platform Commission</li>
                  <li><i class="fa-solid fa-check text-emerald-400 mr-1.5"></i> Priority SEO Listing</li>
                </ul>
              </div>
              <button onclick="openCheckoutModal('SELLER_PACKAGE', 3, 8000, 'Enterprise Store (Unlimited Products)')" class="w-full py-2 rounded-xl bg-slate-800 hover:bg-amber-600 font-bold text-xs text-white transition">
                Upgrade Enterprise
              </button>
            </div>
          </div>

          <!-- Add Product to Marketplace Form (Enforces quota) -->
          <div class="p-4 rounded-xl bg-slate-900/60 border border-slate-800 space-y-3">
            <h4 class="font-bold text-sm text-white">Add New Product to Store</h4>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
              <input id="new-prod-title" placeholder="Product Title (e.g. Smart Watch)" class="p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-white focus:border-blue-500 outline-none">
              <input id="new-prod-price" type="number" placeholder="Price in KES (e.g. 3500)" class="p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-white focus:border-blue-500 outline-none">
              <select id="new-prod-cat" class="p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-white focus:border-blue-500 outline-none">
                <option value="Electronics">Electronics</option>
                <option value="Fashion & Crafts">Fashion & Crafts</option>
                <option value="Home & Living">Home & Living</option>
              </select>
              <input id="new-prod-stock" type="number" placeholder="Stock Quantity (e.g. 10)" class="p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-white focus:border-blue-500 outline-none">
            </div>
            <textarea id="new-prod-desc" rows="2" placeholder="Product Description..." class="w-full p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-xs text-white focus:border-blue-500 outline-none resize-none"></textarea>
            <button onclick="submitNewProduct()" class="px-4 py-2 bg-emerald-600 hover:bg-emerald-500 text-white rounded-xl text-xs font-bold transition">
              <i class="fa-solid fa-plus mr-1"></i> List Product on Marketplace
            </button>
          </div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- TAB 5: VERIFICATION BADGES (PAID BLUE/GOLD BADGES) -->
      <!-- ============================================================ -->
      <div id="tab-content-verification" class="hidden space-y-6">
        <div class="glass-card rounded-2xl p-5 shadow-xl space-y-5">
          <div>
            <h3 class="font-heading font-extrabold text-lg text-white">Paid Verification Badges</h3>
            <p class="text-xs text-slate-400">Elevate your profile with official verified status across posts, stories, and marketplace</p>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <!-- Creator Blue Badge -->
            <div class="p-5 rounded-2xl bg-gradient-to-br from-blue-950/50 to-slate-900 border border-blue-500/40 space-y-4 shadow-lg">
              <div class="flex items-center justify-between">
                <div class="w-10 h-10 rounded-xl bg-blue-600 text-white flex items-center justify-center text-lg font-bold">
                  <i class="fa-solid fa-check"></i>
                </div>
                <span class="text-xs font-bold px-2 py-0.5 rounded-full bg-blue-500/20 text-blue-300 border border-blue-500/30">Monthly</span>
              </div>
              <div>
                <h4 class="font-bold text-base text-white">Creator Verification (Blue Badge)</h4>
                <div class="mt-1 text-2xl font-extrabold text-blue-400">KES 499 <span class="text-xs font-normal text-slate-400">/30 days</span></div>
                <p class="text-xs text-slate-300 mt-2">Verified checkmark, priority search ranking, anti-impersonation protection, and verified story ring.</p>
              </div>
              <button onclick="openCheckoutModal('VERIFICATION_BADGE', 1, 499, 'Creator Verification (Blue Badge)')" class="w-full py-2.5 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-bold text-xs shadow-lg shadow-blue-500/20 transition flex items-center justify-center gap-1.5">
                <i class="fa-solid fa-certificate"></i> Get Blue Badge (KES 499)
              </button>
            </div>

            <!-- VIP Gold Badge -->
            <div class="p-5 rounded-2xl bg-gradient-to-br from-amber-950/50 to-slate-900 border border-amber-500/40 space-y-4 shadow-lg">
              <div class="flex items-center justify-between">
                <div class="w-10 h-10 rounded-xl bg-gradient-to-tr from-amber-500 to-yellow-400 text-slate-950 flex items-center justify-center text-lg font-bold">
                  <i class="fa-solid fa-crown"></i>
                </div>
                <span class="text-xs font-bold px-2 py-0.5 rounded-full bg-amber-500/20 text-amber-300 border border-amber-500/30">Annual VIP</span>
              </div>
              <div>
                <h4 class="font-bold text-base text-white">VIP Annual Gold Badge</h4>
                <div class="mt-1 text-2xl font-extrabold text-amber-400">KES 4,999 <span class="text-xs font-normal text-slate-400">/year</span></div>
                <p class="text-xs text-slate-300 mt-2">Golden VIP checkmark, top explore highlight, direct 24/7 account management, and featured creator feed.</p>
              </div>
              <button onclick="openCheckoutModal('VERIFICATION_BADGE', 2, 4999, 'VIP Annual Gold Badge')" class="w-full py-2.5 rounded-xl bg-gradient-to-r from-amber-500 to-yellow-500 hover:from-amber-400 hover:to-yellow-400 text-slate-950 font-bold text-xs shadow-lg shadow-amber-500/20 transition flex items-center justify-center gap-1.5">
                <i class="fa-solid fa-crown"></i> Get Gold Badge (KES 4,999)
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- TAB 6: META ADS MONETIZATION DASHBOARD -->
      <!-- ============================================================ -->
      <div id="tab-content-meta-ads" class="hidden space-y-6">
        <div class="glass-card rounded-2xl p-5 shadow-xl space-y-5">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="font-heading font-extrabold text-lg text-white flex items-center gap-2">
                <i class="fa-brands fa-meta text-purple-400"></i> Meta Ads Revenue Dashboard
              </h3>
              <p class="text-xs text-slate-400">Platform earnings accumulated during ad impressions & user clicks</p>
            </div>
            <button onclick="refreshMetaOverview()" class="px-3 py-1.5 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg text-xs font-medium transition">
              <i class="fa-solid fa-rotate mr-1"></i> Refresh
            </button>
          </div>

          <!-- Revenue KPI Metrics -->
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
            <div class="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
              <span class="text-[11px] text-slate-400 font-medium">Total Revenue (USD)</span>
              <div id="meta-rev-usd" class="text-xl font-extrabold text-purple-400 mt-1">$259.98</div>
            </div>
            <div class="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
              <span class="text-[11px] text-slate-400 font-medium">Total Revenue (KES)</span>
              <div id="meta-rev-kes" class="text-xl font-extrabold text-emerald-400 mt-1">KES 33,797</div>
            </div>
            <div class="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
              <span class="text-[11px] text-slate-400 font-medium">Total Impressions</span>
              <div id="meta-impressions" class="text-xl font-extrabold text-blue-400 mt-1">12,450</div>
            </div>
            <div class="p-3.5 rounded-xl bg-slate-900 border border-slate-800">
              <span class="text-[11px] text-slate-400 font-medium">Total Clicks (CPC)</span>
              <div id="meta-clicks" class="text-xl font-extrabold text-amber-400 mt-1">642</div>
            </div>
          </div>

          <!-- Active Campaigns List -->
          <div class="space-y-3">
            <h4 class="font-bold text-sm text-slate-200">Active Meta Ad Campaigns</h4>
            <div id="meta-campaigns-list" class="space-y-3">
              <!-- Injected by JS -->
            </div>
          </div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- TAB 7: WEBRTC VOICE NOTES & CALLS -->
      <!-- ============================================================ -->
      <div id="tab-content-calls" class="hidden space-y-6">
        <div class="glass-card rounded-2xl p-5 shadow-xl space-y-5">
          <div>
            <h3 class="font-heading font-extrabold text-lg text-white">Voice Notes, Audio & Video Calls</h3>
            <p class="text-xs text-slate-400">WebRTC real-time signaling via WebSocket & audio recording</p>
          </div>

          <!-- Call Dialer -->
          <div class="p-4 rounded-xl bg-slate-900 border border-slate-800 space-y-3">
            <h4 class="font-bold text-xs text-slate-300">Initiate WebRTC Call</h4>
            <div class="flex items-center gap-3">
              <select id="call-target-user" class="flex-1 p-2.5 bg-slate-950 border border-slate-800 rounded-xl text-xs text-white outline-none">
                <option value="1">🛡️ System Administrator (admin@connecta.app)</option>
                <option value="2">👤 User Two (user2@example.com)</option>
              </select>
              <button onclick="initiateCall('AUDIO')" class="px-4 py-2.5 bg-emerald-600 hover:bg-emerald-500 text-white rounded-xl text-xs font-bold transition flex items-center gap-1.5">
                <i class="fa-solid fa-phone"></i> Audio Call
              </button>
              <button onclick="initiateCall('VIDEO')" class="px-4 py-2.5 bg-blue-600 hover:bg-blue-500 text-white rounded-xl text-xs font-bold transition flex items-center gap-1.5">
                <i class="fa-solid fa-video"></i> Video Call
              </button>
            </div>
          </div>

          <!-- Live Call Screen Simulator -->
          <div id="active-call-screen" class="hidden p-6 rounded-2xl bg-slate-950 border-2 border-emerald-500/50 text-center space-y-4 shadow-2xl">
            <div class="w-16 h-16 rounded-full bg-emerald-600 text-white flex items-center justify-center text-2xl mx-auto animate-bounce">
              <i id="call-screen-icon" class="fa-solid fa-phone"></i>
            </div>
            <div>
              <h4 id="call-screen-title" class="font-heading font-extrabold text-lg text-white">Calling...</h4>
              <p id="call-screen-status" class="text-xs text-emerald-400 font-semibold mt-1">Connecting via WebRTC Signaling...</p>
            </div>
            <div class="flex items-center justify-center gap-3">
              <button onclick="hangupCall()" class="px-6 py-2 bg-red-600 hover:bg-red-500 text-white font-bold rounded-xl text-xs shadow-lg shadow-red-600/30 transition">
                <i class="fa-solid fa-phone-slash mr-1"></i> End Call
              </button>
            </div>
          </div>

          <!-- Voice Note Recorder Simulator -->
          <div class="p-4 rounded-xl bg-slate-900 border border-slate-800 space-y-3">
            <h4 class="font-bold text-xs text-slate-300">Record & Send Voice Note</h4>
            <div class="flex items-center gap-3">
              <div class="flex-1 p-3 bg-slate-950 rounded-xl border border-slate-800 flex items-center gap-3">
                <i class="fa-solid fa-microphone text-rose-500 text-lg"></i>
                <div class="flex-1 h-3 bg-slate-800 rounded-full overflow-hidden flex items-center px-1">
                  <div class="w-2/3 h-1.5 bg-gradient-to-r from-rose-500 to-orange-400 rounded-full animate-pulse"></div>
                </div>
                <span class="text-xs font-mono text-slate-400">0:14</span>
              </div>
              <button onclick="sendVoiceNoteSample()" class="px-4 py-3 bg-rose-600 hover:bg-rose-500 text-white font-bold rounded-xl text-xs transition flex items-center gap-1.5">
                <i class="fa-solid fa-paper-plane"></i> Send Voice
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- TAB 8: GO-MAILER & OTP CENTER -->
      <!-- ============================================================ -->
      <div id="tab-content-mailer" class="hidden space-y-6">
        <div class="glass-card rounded-2xl p-5 shadow-xl space-y-5">
          <div>
            <h3 class="font-heading font-extrabold text-lg text-white flex items-center gap-2">
              <i class="fa-solid fa-paper-plane text-rose-400"></i> Go-Mailer & OTP Service
            </h3>
            <p class="text-xs text-slate-400">Email notifications, security OTP codes, and SMTP delivery logs</p>
          </div>

          <!-- OTP Tester -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div class="p-4 rounded-xl bg-slate-900 border border-slate-800 space-y-3">
              <h4 class="font-bold text-xs text-slate-300">1. Send OTP Verification Code</h4>
              <input id="otp-input-email" type="email" value="faithachimbi@gmail.com" placeholder="Recipient Email" class="w-full p-2.5 bg-slate-950 border border-slate-800 rounded-lg text-xs text-white outline-none">
              <select id="otp-input-purpose" class="w-full p-2.5 bg-slate-950 border border-slate-800 rounded-lg text-xs text-white outline-none">
                <option value="REGISTRATION">Registration Account Verification</option>
                <option value="PASSWORD_RESET">Password Reset Code</option>
                <option value="LOGIN">Two-Factor Authentication (2FA)</option>
              </select>
              <button onclick="sendOtpCode()" class="w-full py-2 bg-blue-600 hover:bg-blue-500 text-white font-bold text-xs rounded-xl transition">
                <i class="fa-solid fa-envelope mr-1"></i> Dispatch OTP via GoMailer
              </button>
            </div>

            <div class="p-4 rounded-xl bg-slate-900 border border-slate-800 space-y-3">
              <h4 class="font-bold text-xs text-slate-300">2. Validate OTP Code</h4>
              <input id="otp-validate-code" placeholder="Enter 6-Digit Code (e.g. 849201)" class="w-full p-2.5 bg-slate-950 border border-slate-800 rounded-lg text-xs text-white outline-none font-mono tracking-widest text-center text-lg">
              <div id="otp-validation-result" class="text-xs font-semibold text-slate-400 min-h-[20px]"></div>
              <button onclick="verifyOtpCode()" class="w-full py-2 bg-emerald-600 hover:bg-emerald-500 text-white font-bold text-xs rounded-xl transition">
                <i class="fa-solid fa-check mr-1"></i> Verify OTP
              </button>
            </div>
          </div>

          <!-- Sent Emails Log Viewer -->
          <div class="space-y-3">
            <h4 class="font-bold text-xs text-slate-300">Recent Dispatched Email Templates</h4>
            <div id="mailer-logs-list" class="space-y-2">
              <!-- Logs injected by JS -->
            </div>
          </div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- TAB 9: FRIENDS, BLOCK & REPORT -->
      <!-- ============================================================ -->
      <div id="tab-content-friends" class="hidden space-y-6">
        <div class="glass-card rounded-2xl p-5 shadow-xl space-y-5">
          <div>
            <h3 class="font-heading font-extrabold text-lg text-white">Friends, Safety, Block & Report</h3>
            <p class="text-xs text-slate-400">Manage friendships, block abusive accounts, and submit moderation reports</p>
          </div>

          <!-- User Moderation & Block Action -->
          <div class="p-4 rounded-xl bg-slate-900 border border-slate-800 space-y-3">
            <h4 class="font-bold text-xs text-slate-300">Manage User Relationships</h4>
            <div class="flex items-center gap-3">
              <select id="user-safety-target" class="flex-1 p-2.5 bg-slate-950 border border-slate-800 rounded-xl text-xs text-white outline-none">
                <option value="2">👤 User Two (user2@example.com)</option>
                <option value="1">🛡️ System Admin (admin@connecta.app)</option>
              </select>
              <button onclick="sendFriendRequest()" class="px-3.5 py-2.5 bg-blue-600 hover:bg-blue-500 text-white font-bold text-xs rounded-xl transition">
                <i class="fa-solid fa-user-plus mr-1"></i> Add Friend
              </button>
              <button onclick="toggleBlockUser()" class="px-3.5 py-2.5 bg-rose-600 hover:bg-rose-500 text-white font-bold text-xs rounded-xl transition">
                <i class="fa-solid fa-ban mr-1"></i> Block / Unblock
              </button>
            </div>
          </div>

          <!-- Submit Report Form -->
          <div class="p-4 rounded-xl bg-slate-900 border border-slate-800 space-y-3">
            <h4 class="font-bold text-xs text-slate-300">Submit Trust & Safety Report</h4>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
              <select id="report-target-type" class="p-2.5 bg-slate-950 border border-slate-800 rounded-lg text-white outline-none">
                <option value="POST">Post</option>
                <option value="USER">User Account</option>
                <option value="PRODUCT">Marketplace Product</option>
                <option value="COMMENT">Comment</option>
              </select>
              <input id="report-target-id" type="number" value="1" placeholder="Target ID" class="p-2.5 bg-slate-950 border border-slate-800 rounded-lg text-white outline-none">
            </div>
            <input id="report-reason" placeholder="Reason (e.g. Inappropriate content, Spam, Counterfeit)" class="w-full p-2.5 bg-slate-950 border border-slate-800 rounded-lg text-xs text-white outline-none">
            <button onclick="submitReport()" class="px-4 py-2 bg-amber-600 hover:bg-amber-500 text-white font-bold text-xs rounded-xl transition">
              <i class="fa-solid fa-shield-halved mr-1"></i> Submit Report to Moderation
            </button>
          </div>
        </div>
      </div>

    </div>

    <!-- Right Sidebar (3 Cols) - Real-Time Events & Live API Console -->
    <div class="lg:col-span-3 space-y-4">
      <!-- Live WebRTC & WebSocket Stream Box -->
      <div class="glass-card rounded-2xl p-4 shadow-lg space-y-3">
        <div class="flex items-center justify-between">
          <h4 class="font-bold text-slate-200 text-xs uppercase tracking-wider flex items-center gap-2">
            <i class="fa-solid fa-bolt text-amber-400"></i> Real-Time Stream
          </h4>
          <span class="text-[10px] text-slate-500 font-mono">/ws</span>
        </div>
        <div id="ws-logs-stream" class="h-56 overflow-y-auto font-mono text-[11px] p-2.5 bg-slate-950 rounded-xl border border-slate-800/80 space-y-1.5 scrollbar-thin text-slate-300">
          <div class="text-slate-500 italic">Listening for live WebSocket events...</div>
        </div>
      </div>

      <!-- Payment History Box -->
      <div class="glass-card rounded-2xl p-4 shadow-lg space-y-3">
        <h4 class="font-bold text-slate-200 text-xs uppercase tracking-wider flex items-center gap-2">
          <i class="fa-solid fa-receipt text-emerald-400"></i> Recent Payments
        </h4>
        <div id="payments-history-list" class="space-y-2 text-xs">
          <!-- Injected by JS -->
        </div>
      </div>
    </div>

  </main>

  <!-- MULTI-GATEWAY CHECKOUT MODAL (M-Pesa STK, Card, Binance USDT) -->
  <div id="checkout-modal" class="hidden fixed inset-0 z-50 bg-slate-950/80 backdrop-blur-sm flex items-center justify-center p-4">
    <div class="glass-card w-full max-w-md rounded-2xl p-6 shadow-2xl border border-slate-700 space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="font-heading font-extrabold text-lg text-white">Complete Secure Payment</h3>
        <button onclick="closeCheckoutModal()" class="text-slate-400 hover:text-white text-lg"><i class="fa-solid fa-xmark"></i></button>
      </div>

      <div class="p-3 bg-slate-900 rounded-xl border border-slate-800">
        <div class="text-xs text-slate-400">Payment For:</div>
        <div id="modal-item-name" class="font-bold text-white text-sm">Seller Pro Subscription</div>
        <div id="modal-item-price" class="text-xl font-extrabold text-emerald-400 mt-1">KES 3,500</div>
      </div>

      <!-- Provider Tabs -->
      <div class="grid grid-cols-3 gap-2">
        <button onclick="selectPayProvider('MPESA')" id="btn-pay-mpesa" class="p-2.5 rounded-xl border border-emerald-500 bg-emerald-500/20 text-emerald-400 text-xs font-bold flex flex-col items-center gap-1">
          <i class="fa-solid fa-mobile-screen text-base"></i> M-Pesa
        </button>
        <button onclick="selectPayProvider('CARD')" id="btn-pay-card" class="p-2.5 rounded-xl border border-slate-800 bg-slate-900 text-slate-400 text-xs font-bold flex flex-col items-center gap-1">
          <i class="fa-solid fa-credit-card text-base"></i> Card
        </button>
        <button onclick="selectPayProvider('BINANCE')" id="btn-pay-binance" class="p-2.5 rounded-xl border border-slate-800 bg-slate-900 text-slate-400 text-xs font-bold flex flex-col items-center gap-1">
          <i class="fa-brands fa-bitcoin text-base"></i> Binance
        </button>
      </div>

      <!-- M-Pesa Input Section -->
      <div id="pay-section-mpesa" class="space-y-2 text-xs">
        <label class="font-semibold text-slate-300">M-Pesa Registered Phone Number:</label>
        <input id="pay-mpesa-phone" value="+254712345678" class="w-full p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-white font-mono outline-none">
        <p class="text-[11px] text-slate-400">An STK PIN prompt will be sent instantly to this Safaricom phone.</p>
      </div>

      <!-- Card Input Section -->
      <div id="pay-section-card" class="hidden space-y-2 text-xs">
        <label class="font-semibold text-slate-300">Card Details (Visa / Mastercard):</label>
        <input id="pay-card-num" value="4242 •••• •••• 4242" class="w-full p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-white font-mono outline-none">
        <div class="grid grid-cols-2 gap-2">
          <input value="12/28" placeholder="MM/YY" class="p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-white text-center font-mono outline-none">
          <input value="892" placeholder="CVV" class="p-2.5 bg-slate-900 border border-slate-800 rounded-lg text-white text-center font-mono outline-none">
        </div>
      </div>

      <!-- Binance Crypto Input Section -->
      <div id="pay-section-binance" class="hidden space-y-2 text-xs text-center">
        <div class="p-3 bg-slate-900 rounded-xl border border-slate-800 space-y-2">
          <span class="font-bold text-amber-400">Binance Pay USDT TRC20 / BEP20</span>
          <img src="https://api.qrserver.com/v1/create-qr-code/?size=140x140&data=binancepay://connecta_usdt" class="mx-auto rounded-lg border border-amber-500/30" alt="QR">
          <p class="text-[10px] font-mono text-slate-400 break-all">TQ8A3x8f19B22cE49zL7kM9n8P1q9xY2Zt</p>
        </div>
      </div>

      <button onclick="executePayment()" class="w-full py-3 bg-emerald-600 hover:bg-emerald-500 text-white font-bold text-sm rounded-xl shadow-lg shadow-emerald-600/30 transition flex items-center justify-center gap-2">
        <i class="fa-solid fa-lock"></i> Authorize Payment & Activate
      </button>
    </div>
  </div>

  <!-- Client-Side State & Real-Time Engine -->
  <script>
    const USERS = {
      faith: {
        id: 3,
        username: 'faith_dev',
        name: 'Faith Achimbi',
        email: 'faithachimbi@gmail.com',
        role: 'SELLER',
        avatar: 'https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=400',
        token: 'mock-faith-token',
        is_verified: true
      },
      admin: {
        id: 1,
        username: 'testuser',
        name: 'System Admin (User 1)',
        email: 'admin@connecta.com',
        role: 'ADMIN',
        avatar: 'https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400',
        token: 'mock-admin-token',
        is_verified: true
      },
      user2: {
        id: 2,
        username: 'user2',
        name: 'User Two',
        email: 'user2@example.com',
        role: 'REGULAR',
        avatar: 'https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400',
        token: 'mock-user2-token',
        is_verified: false
      }
    };

    let currentUser = USERS.faith;
    let authToken = '';
    let ws = null;
    let currentTab = 'feed';
    let currentProvider = 'MPESA';
    let checkoutData = { for: 'SELLER_PACKAGE', ref_id: 2, amount: 3500, label: 'Growth Seller Pro' };

    const EMOJIS = ['👍', '❤️', '🔥', '😂', '😮', '😢', '😡', '🎉', '👏', '💯', '✨', '🚀'];

    async function loginAs(userKey) {
      currentUser = USERS[userKey];
      try {
        const res = await fetch('/api/auth/login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ email: currentUser.email, password: 'Password123!' })
        });
        const data = await res.json();
        if (data.data?.access_token) {
          authToken = data.data.access_token;
        }
      } catch (err) {
        console.warn('Login fallback', err);
      }
      updateUserUI();
      connectWebSocket();
      loadFeed();
      loadStories();
      loadMarketplace();
      loadPaymentsHistory();
    }

    function updateUserUI() {
      document.getElementById('cur-user-name').innerText = currentUser.name;
      document.getElementById('cur-user-email').innerText = currentUser.email;
      document.getElementById('cur-user-avatar').src = currentUser.avatar;
      document.getElementById('composer-avatar').src = currentUser.avatar;
      document.getElementById('cur-user-role').innerText = currentUser.role;

      const badge = document.getElementById('cur-user-verified-badge');
      if (currentUser.is_verified) {
        badge.classList.remove('hidden');
      } else {
        badge.classList.add('hidden');
      }
    }

    function switchUser(key) {
      document.getElementById('btn-user-faith').className = key === 'faith' ? 'px-3 py-1.5 rounded-lg font-semibold transition bg-blue-600 text-white shadow-md' : 'px-3 py-1.5 rounded-lg font-semibold transition text-slate-300 hover:bg-slate-800';
      document.getElementById('btn-user-admin').className = key === 'admin' ? 'px-3 py-1.5 rounded-lg font-semibold transition bg-blue-600 text-white shadow-md' : 'px-3 py-1.5 rounded-lg font-semibold transition text-slate-300 hover:bg-slate-800';
      document.getElementById('btn-user-user2').className = key === 'user2' ? 'px-3 py-1.5 rounded-lg font-semibold transition bg-blue-600 text-white shadow-md' : 'px-3 py-1.5 rounded-lg font-semibold transition text-slate-300 hover:bg-slate-800';
      loginAs(key);
    }

    function setTab(tabName) {
      currentTab = tabName;
      const allTabs = ['feed', 'stories', 'marketplace', 'seller', 'verification', 'meta-ads', 'calls', 'mailer', 'friends'];
      allTabs.forEach(t => {
        const el = document.getElementById('tab-content-' + t);
        const btn = document.getElementById('tab-btn-' + t);
        if (el) el.classList.add('hidden');
        if (btn) {
          btn.classList.remove('bg-blue-600/20', 'text-blue-400', 'border', 'border-blue-500/30', 'font-semibold');
          btn.classList.add('text-slate-300');
        }
      });

      const activeEl = document.getElementById('tab-content-' + tabName);
      const activeBtn = document.getElementById('tab-btn-' + tabName);
      if (activeEl) activeEl.classList.remove('hidden');
      if (activeBtn) {
        activeBtn.classList.remove('text-slate-300');
        activeBtn.classList.add('bg-blue-600/20', 'text-blue-400', 'border', 'border-blue-500/30', 'font-semibold');
      }

      if (tabName === 'stories') loadStories();
      if (tabName === 'marketplace') loadMarketplace();
      if (tabName === 'meta-ads') refreshMetaOverview();
      if (tabName === 'mailer') loadMailerLogs();
    }

    // Connect WebSocket
    function connectWebSocket() {
      if (ws) ws.close();
      const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
      const wsUrl = proto + '//' + location.host + '/ws?token=' + authToken;
      ws = new WebSocket(wsUrl);

      ws.onopen = () => {
        document.getElementById('ws-indicator').className = 'w-2.5 h-2.5 rounded-full bg-emerald-500';
        document.getElementById('ws-status-text').innerText = 'WS Connected';
        logWsEvent('Connected to Connecta Real-Time Hub');
      };

      ws.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          logWsEvent(data.type + ': ' + (data.message?.message_text || data.payload?.content || data.type));
          if (data.type === 'NEW_MESSAGE') {
            // handle new message
          } else if (data.type === 'INCOMING_CALL') {
            alert('📞 Incoming ' + data.payload.call_type + ' Call from ' + data.payload.caller.name);
          }
        } catch (e) {}
      };

      ws.onclose = () => {
        document.getElementById('ws-indicator').className = 'w-2.5 h-2.5 rounded-full bg-amber-500';
        document.getElementById('ws-status-text').innerText = 'WS Disconnected';
      };
    }

    function logWsEvent(text) {
      const stream = document.getElementById('ws-logs-stream');
      const div = document.createElement('div');
      div.className = 'text-xs text-emerald-400';
      div.innerHTML = '<span class="text-slate-500">[' + new Date().toLocaleTimeString() + ']</span> ' + text;
      stream.appendChild(div);
      stream.scrollTop = stream.scrollHeight;
    }

    // ==================== FEED & POSTS ====================
    async function loadFeed() {
      try {
        const res = await fetch('/api/posts', {
          headers: { 'Authorization': 'Bearer ' + authToken }
        });
        const data = await res.json();
        const posts = data.data?.posts || [];
        renderPosts(posts);
      } catch (err) {
        console.error('Failed to load posts', err);
      }
    }

    function renderPosts(posts) {
      const container = document.getElementById('feed-posts-container');
      container.innerHTML = '';

      posts.forEach(p => {
        const user = p.user || { name: 'User', avatar_url: 'https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400' };
        const postCard = document.createElement('div');
        postCard.className = 'glass-card rounded-2xl p-4 shadow-xl space-y-3';
        
        let taggedHtml = '';
        if (p.tagged_users && p.tagged_users.length > 0) {
          taggedHtml = '<span class="text-xs text-slate-400"> — with ' + p.tagged_users.map(u => '<strong class="text-blue-400 font-semibold">' + u.name + '</strong>').join(', ') + '</span>';
        }

        let mediaHtml = '';
        if (p.media && p.media.length > 0) {
          mediaHtml = '<div class="mt-2 rounded-xl overflow-hidden border border-slate-800"><img src="' + p.media[0].media_url + '" class="w-full max-h-96 object-cover" alt="Media"></div>';
        }

        let sharedHtml = '';
        if (p.shared_post) {
          sharedHtml = '<div class="mt-3 p-3 bg-slate-900/80 rounded-xl border border-slate-800 text-xs space-y-1.5"><div class="font-bold text-slate-200">' + (p.shared_post.user?.name || 'User') + '</div><p class="text-slate-300">' + p.shared_post.content + '</p></div>';
        }

        postCard.innerHTML = \`
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-3">
              <img src="\${user.avatar_url}" class="w-10 h-10 rounded-full object-cover border border-slate-700">
              <div>
                <div class="flex items-center gap-1.5">
                  <h4 class="font-bold text-sm text-white">\${user.name}</h4>
                  \${user.verification_status === 'VERIFIED' ? '<span class="w-4 h-4 rounded-full bg-blue-600 text-white flex items-center justify-center text-[8px] font-bold"><i class="fa-solid fa-check"></i></span>' : ''}
                  \${taggedHtml}
                </div>
                <span class="text-[11px] text-slate-400">\${new Date(p.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })} • Public</span>
              </div>
            </div>
            <div class="flex items-center gap-1">
              <button onclick="toggleSavePost(\${p.id})" class="text-xs text-slate-400 hover:text-amber-400 p-1.5 rounded-lg transition" title="Save / Bookmark">
                <i class="\${p.is_saved ? 'fa-solid text-amber-400' : 'fa-regular'} fa-bookmark"></i>
              </button>
            </div>
          </div>

          <p class="text-sm text-slate-200 leading-relaxed">\${p.content}</p>
          \${mediaHtml}
          \${sharedHtml}

          <!-- Reactions & Actions -->
          <div class="pt-2 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-400">
            <div class="flex items-center gap-1">
              <span class="text-base">👍❤️🔥</span>
              <span class="font-semibold text-slate-300 ml-1">\${p.likes_count} reactions</span>
            </div>
            <div class="flex items-center gap-3">
              <span>\${p.comments_count} comments</span>
              <span>\${p.shares_count} shares</span>
            </div>
          </div>

          <!-- Buttons Bar -->
          <div class="pt-2 border-t border-slate-800/80 grid grid-cols-3 gap-2 text-xs font-semibold text-slate-300">
            <div class="relative group flex justify-center">
              <button onclick="reactToPost(\${p.id}, 'LIKE')" class="w-full py-1.5 rounded-lg hover:bg-slate-800 transition flex items-center justify-center gap-1.5 \${p.user_reaction ? 'text-blue-400 font-bold' : ''}">
                <i class="fa-regular fa-thumbs-up"></i> \${p.user_reaction || 'Like'}
              </button>
            </div>
            <button onclick="focusCommentInput(\${p.id})" class="py-1.5 rounded-lg hover:bg-slate-800 transition flex items-center justify-center gap-1.5">
              <i class="fa-regular fa-comment"></i> Comment
            </button>
            <button onclick="sharePost(\${p.id})" class="py-1.5 rounded-lg hover:bg-slate-800 transition flex items-center justify-center gap-1.5">
              <i class="fa-solid fa-share"></i> Share
            </button>
          </div>
        \`;

        container.appendChild(postCard);
      });
    }

    async function createPost() {
      const content = document.getElementById('post-input-content').value;
      if (!content) return;

      const checkedTags = Array.from(document.querySelectorAll('.tag-checkbox:checked')).map(el => Number(el.value));

      await fetch('/api/posts', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({
          content,
          tagged_user_ids: checkedTags
        })
      });

      document.getElementById('post-input-content').value = '';
      loadFeed();
    }

    async function reactToPost(postId, reactionType) {
      await fetch('/api/posts/' + postId + '/like', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({ reaction_type: reactionType })
      });
      loadFeed();
    }

    async function sharePost(postId) {
      await fetch('/api/posts/' + postId + '/share', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({ content: 'Check out this awesome post on Connecta!' })
      });
      alert('Post shared to your timeline successfully! 🚀');
      loadFeed();
    }

    async function toggleSavePost(postId) {
      await fetch('/api/posts/' + postId + '/save', {
        method: 'POST',
        headers: { 'Authorization': 'Bearer ' + authToken }
      });
      loadFeed();
    }

    function toggleTagFriends() {
      const el = document.getElementById('tag-selector');
      el.classList.toggle('hidden');
    }

    function insertPostEmoji(emoji) {
      document.getElementById('post-input-content').value += ' ' + emoji;
    }

    function addSampleMedia() {
      document.getElementById('post-input-content').value += ' [Image Attached: https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=800]';
    }

    // ==================== STORIES ====================
    async function loadStories() {
      const stream = document.getElementById('stories-stream');
      const emojisContainer = document.getElementById('emoji-pack-list');

      emojisContainer.innerHTML = EMOJIS.map(e => \`<button onclick="replyStoryEmoji('\${e}')" class="p-2 rounded-xl bg-slate-800 hover:bg-pink-600 transition">\${e}</button>\`).join('');

      try {
        const res = await fetch('/api/stories', {
          headers: { 'Authorization': 'Bearer ' + authToken }
        });
        const data = await res.json();
        const stories = data.data?.stories || [];

        stream.innerHTML = stories.map(s => \`
          <div class="glass-card rounded-2xl overflow-hidden border border-pink-500/30 flex flex-col justify-between h-56 relative group">
            <img src="\${s.media_url}" class="absolute inset-0 w-full h-full object-cover">
            <div class="absolute inset-0 bg-gradient-to-t from-slate-950 via-slate-950/20 to-transparent"></div>
            <div class="relative z-10 p-3 flex items-center gap-2">
              <img src="\${s.user?.avatar_url || 'https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400'}" class="w-8 h-8 rounded-full object-cover border-2 border-pink-500">
              <span class="text-xs font-bold text-white truncate">\${s.user?.name || 'User'}</span>
            </div>
            <div class="relative z-10 p-3 space-y-2">
              <p class="text-xs text-white font-medium drop-shadow">\${s.caption || ''}</p>
              <div class="flex items-center gap-1">
                <button onclick="replyToStory(\${s.id}, '❤️')" class="p-1 rounded bg-slate-900/80 text-sm hover:scale-125 transition">❤️</button>
                <button onclick="replyToStory(\${s.id}, '🔥')" class="p-1 rounded bg-slate-900/80 text-sm hover:scale-125 transition">🔥</button>
                <button onclick="replyToStory(\${s.id}, '👏')" class="p-1 rounded bg-slate-900/80 text-sm hover:scale-125 transition">👏</button>
              </div>
            </div>
          </div>
        \`).join('');
      } catch (err) {}
    }

    async function replyToStory(storyId, emoji) {
      await fetch('/api/stories/' + storyId + '/reply', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({ emoji })
      });
      alert('Story reply (' + emoji + ') sent to creator via DM!');
    }

    // ==================== MARKETPLACE ====================
    async function loadMarketplace(category = 'ALL') {
      const grid = document.getElementById('marketplace-products-grid');
      try {
        const res = await fetch('/api/marketplace/products?category=' + category);
        const data = await res.json();
        const products = data.data?.products || [];

        grid.innerHTML = products.map(p => \`
          <div class="glass-card rounded-2xl overflow-hidden border \${p.is_boosted ? 'border-amber-500/50 shadow-amber-500/10 shadow-lg' : 'border-slate-800'} flex flex-col justify-between">
            <div class="relative">
              <img src="\${p.images[0]}" class="w-full h-44 object-cover">
              \${p.is_boosted ? '<span class="absolute top-2 right-2 px-2.5 py-1 rounded-full bg-gradient-to-r from-amber-500 to-yellow-400 text-slate-950 font-extrabold text-[10px] shadow-lg"><i class="fa-solid fa-bolt mr-1"></i> BOOSTED</span>' : ''}
            </div>
            <div class="p-4 space-y-2 flex-1 flex flex-col justify-between">
              <div>
                <div class="text-[11px] text-blue-400 font-semibold uppercase tracking-wider">\${p.category}</div>
                <h4 class="font-bold text-sm text-white mt-0.5">\${p.title}</h4>
                <div class="text-base font-extrabold text-emerald-400 mt-1">KES \${p.price.toLocaleString()}</div>
                <p class="text-xs text-slate-400 mt-1 line-clamp-2">\${p.description}</p>
              </div>

              <div class="pt-3 border-t border-slate-800 flex items-center justify-between gap-2">
                <button onclick="boostProduct(\${p.id})" class="px-3 py-1.5 rounded-lg bg-amber-500/20 hover:bg-amber-500/30 text-amber-300 text-xs font-bold transition">
                  <i class="fa-solid fa-rocket mr-1"></i> Boost
                </button>
                <button onclick="openCheckoutModal('ORDER', \${p.id}, \${p.price}, '\${p.title}')" class="px-4 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold shadow-md transition">
                  Buy Now
                </button>
              </div>
            </div>
          </div>
        \`).join('');
      } catch (e) {}
    }

    function filterMarketplace(cat) {
      loadMarketplace(cat);
    }

    async function boostProduct(prodId) {
      const res = await fetch('/api/seller/boost-product', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({ product_id: prodId, duration_days: 7 })
      });
      const data = await res.json();
      alert(data.message || 'Product boosted successfully! 🚀');
      loadMarketplace();
    }

    async function submitNewProduct() {
      const title = document.getElementById('new-prod-title').value;
      const price = document.getElementById('new-prod-price').value;
      const category = document.getElementById('new-prod-cat').value;
      const stock = document.getElementById('new-prod-stock').value || 5;
      const desc = document.getElementById('new-prod-desc').value;

      if (!title || !price) {
        alert('Please fill product title and price');
        return;
      }

      const res = await fetch('/api/marketplace/products', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({
          title,
          price: Number(price),
          category,
          stock_quantity: Number(stock),
          description: desc
        })
      });

      const data = await res.json();
      if (data.success) {
        alert('Product listed successfully!');
        setTab('marketplace');
      } else {
        alert(data.error || 'Failed to list product. Check your package limits.');
      }
    }

    // ==================== CHECKOUT MODAL ====================
    function openCheckoutModal(payFor, refId, amount, label) {
      checkoutData = { for: payFor, ref_id: refId, amount, label };
      document.getElementById('modal-item-name').innerText = label;
      document.getElementById('modal-item-price').innerText = 'KES ' + Number(amount).toLocaleString();
      document.getElementById('checkout-modal').classList.remove('hidden');
    }

    function closeCheckoutModal() {
      document.getElementById('checkout-modal').classList.add('hidden');
    }

    function selectPayProvider(p) {
      currentProvider = p;
      ['mpesa', 'card', 'binance'].forEach(k => {
        document.getElementById('pay-section-' + k).classList.add('hidden');
        document.getElementById('btn-pay-' + k).className = 'p-2.5 rounded-xl border border-slate-800 bg-slate-900 text-slate-400 text-xs font-bold flex flex-col items-center gap-1';
      });

      document.getElementById('pay-section-' + p.toLowerCase()).classList.remove('hidden');
      document.getElementById('btn-pay-' + p.toLowerCase()).className = 'p-2.5 rounded-xl border border-emerald-500 bg-emerald-500/20 text-emerald-400 text-xs font-bold flex flex-col items-center gap-1';
    }

    async function executePayment() {
      if (checkoutData.for === 'VERIFICATION_BADGE') {
        const res = await fetch('/api/verification/apply', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer ' + authToken
          },
          body: JSON.stringify({
            plan_id: checkoutData.ref_id,
            payment_provider: currentProvider
          })
        });
        const data = await res.json();
        alert(data.message || 'Verification badge activated!');
        closeCheckoutModal();
        loginAs('faith');
      } else if (checkoutData.for === 'SELLER_PACKAGE') {
        const res = await fetch('/api/seller/apply', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer ' + authToken
          },
          body: JSON.stringify({
            package_id: checkoutData.ref_id,
            business_name: 'Faith Studio',
            business_category: 'Electronics',
            payment_provider: currentProvider
          })
        });
        const data = await res.json();
        alert(data.message || 'Seller Package Activated!');
        closeCheckoutModal();
      } else if (checkoutData.for === 'ORDER') {
        const res = await fetch('/api/marketplace/orders', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer ' + authToken
          },
          body: JSON.stringify({
            product_id: checkoutData.ref_id,
            quantity: 1,
            delivery_address: 'Kilimani, Nairobi',
            delivery_phone: '+254712345678',
            payment_provider: currentProvider
          })
        });
        const data = await res.json();
        alert(data.message || 'Order placed and paid successfully!');
        closeCheckoutModal();
      }

      loadPaymentsHistory();
    }

    async function loadPaymentsHistory() {
      const container = document.getElementById('payments-history-list');
      try {
        const res = await fetch('/api/payments/history', {
          headers: { 'Authorization': 'Bearer ' + authToken }
        });
        const data = await res.json();
        const payments = data.data?.payments || [];

        container.innerHTML = payments.slice(0, 5).map(p => \`
          <div class="p-2.5 rounded-xl bg-slate-900 border border-slate-800 flex items-center justify-between">
            <div>
              <div class="font-bold text-white">\${p.payment_for}</div>
              <div class="text-[10px] text-slate-400 font-mono">\${p.provider} • \${p.transaction_reference}</div>
            </div>
            <span class="text-emerald-400 font-bold">\${p.currency} \${p.amount.toLocaleString()}</span>
          </div>
        \`).join('');
      } catch (e) {}
    }

    // ==================== META ADS EARNINGS ====================
    async function clickMetaAd(adId) {
      await fetch('/api/meta-ads/click', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ad_id: adId })
      });
      refreshMetaOverview();
    }

    async function refreshMetaOverview() {
      try {
        const res = await fetch('/api/meta-ads/earnings-overview', {
          headers: { 'Authorization': 'Bearer ' + authToken }
        });
        const data = await res.json();
        const o = data.data?.overview || {};
        document.getElementById('meta-rev-usd').innerText = '$' + o.total_revenue_usd;
        document.getElementById('meta-rev-kes').innerText = 'KES ' + o.total_revenue_kes?.toLocaleString();
        document.getElementById('meta-impressions').innerText = o.total_impressions?.toLocaleString();
        document.getElementById('meta-clicks').innerText = o.total_clicks?.toLocaleString();
        document.getElementById('nav-meta-earnings').innerText = '$' + o.total_revenue_usd;

        const list = document.getElementById('meta-campaigns-list');
        list.innerHTML = (data.data?.campaigns || []).map(c => \`
          <div class="p-3 bg-slate-900 rounded-xl border border-slate-800 flex items-center justify-between">
            <div>
              <div class="font-bold text-white">\${c.campaign_name}</div>
              <div class="text-xs text-slate-400 mt-0.5">CPM: $\${c.cpm_rate_usd} | CPC: $\${c.cpc_rate_usd} | Clicks: \${c.clicks_count}</div>
            </div>
            <div class="text-right">
              <div class="text-sm font-extrabold text-purple-400">$\${c.total_revenue_usd}</div>
              <span class="text-[10px] text-emerald-400 font-bold">Active Campaign</span>
            </div>
          </div>
        \`).join('');
      } catch (e) {}
    }

    // ==================== GO-MAILER OTP ====================
    async function sendOtpCode() {
      const email = document.getElementById('otp-input-email').value;
      const purpose = document.getElementById('otp-input-purpose').value;
      const res = await fetch('/api/mailer/send-otp', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, purpose, name: currentUser.name })
      });
      const data = await res.json();
      alert('Security OTP sent to ' + email + ' (GoMailer Preview Code: ' + (data.data?.preview_otp || 'Generated') + ')');
      if (data.data?.preview_otp) {
        document.getElementById('otp-validate-code').value = data.data.preview_otp;
      }
      loadMailerLogs();
    }

    async function verifyOtpCode() {
      const email = document.getElementById('otp-input-email').value;
      const otp = document.getElementById('otp-validate-code').value;
      const res = await fetch('/api/mailer/verify-otp', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, otp })
      });
      const data = await res.json();
      const resultEl = document.getElementById('otp-validation-result');
      if (data.success) {
        resultEl.innerHTML = '<span class="text-emerald-400">✓ ' + data.message + '</span>';
      } else {
        resultEl.innerHTML = '<span class="text-rose-400">✗ ' + data.error + '</span>';
      }
    }

    async function loadMailerLogs() {
      const list = document.getElementById('mailer-logs-list');
      try {
        const res = await fetch('/api/mailer/logs');
        const data = await res.json();
        const logs = data.data?.logs || [];
        list.innerHTML = logs.slice(0, 4).map(l => \`
          <div class="p-3 bg-slate-900 rounded-xl border border-slate-800 space-y-1">
            <div class="flex items-center justify-between text-xs">
              <span class="font-bold text-slate-200">\${l.subject}</span>
              <span class="px-2 py-0.5 rounded bg-emerald-500/20 text-emerald-300 font-mono text-[10px]">SENT</span>
            </div>
            <p class="text-[11px] text-slate-400">To: \${l.to_email} • \${new Date(l.sent_at).toLocaleTimeString()}</p>
          </div>
        \`).join('');
      } catch (e) {}
    }

    // ==================== WEBRTC CALLS ====================
    async function initiateCall(callType) {
      const targetId = document.getElementById('call-target-user').value;
      const res = await fetch('/api/calls/initiate', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({ receiver_id: targetId, call_type: callType })
      });
      const data = await res.json();
      document.getElementById('active-call-screen').classList.remove('hidden');
      document.getElementById('call-screen-title').innerText = callType + ' Call Active with ' + data.data.receiver.name;
    }

    function hangupCall() {
      document.getElementById('active-call-screen').classList.add('hidden');
      alert('Call ended.');
    }

    function sendVoiceNoteSample() {
      alert('Voice note dispatched to conversation members via WebSocket! 🎙️');
    }

    // ==================== FRIENDSHIPS & BLOCK ====================
    async function sendFriendRequest() {
      const targetId = document.getElementById('user-safety-target').value;
      const res = await fetch('/api/friendships/request', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({ addressee_id: targetId })
      });
      const data = await res.json();
      alert(data.message || 'Friend request sent!');
    }

    async function toggleBlockUser() {
      const targetId = document.getElementById('user-safety-target').value;
      const res = await fetch('/api/blocks/toggle', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({ target_user_id: targetId })
      });
      const data = await res.json();
      alert(data.message || 'Block toggled');
      loadFeed();
    }

    async function submitReport() {
      const targetType = document.getElementById('report-target-type').value;
      const targetId = document.getElementById('report-target-id').value;
      const reason = document.getElementById('report-reason').value || 'Suspicious behavior';

      const res = await fetch('/api/reports/submit', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ' + authToken
        },
        body: JSON.stringify({ target_type: targetType, target_id: targetId, reason })
      });
      const data = await res.json();
      alert(data.message || 'Report submitted for review');
    }

    // Initial load
    loginAs('faith');
  </script>
</body>
</html>`;
}
