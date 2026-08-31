import express, { Request, Response } from 'express';
import cors from 'cors';
import http from 'http';
import path from 'path';
import { WebSocketServer } from 'ws';
import dotenv from 'dotenv';

import { authRouter } from './src/routes/auth.js';
import { usersRouter } from './src/routes/users.js';
import { postsRouter } from './src/routes/posts.js';
import { feedRouter } from './src/routes/feed.js';
import { storiesRouter } from './src/routes/stories.js';
import { messengerRouter } from './src/routes/messenger.js';
import { notificationsRouter } from './src/routes/notifications.js';
import { searchRouter } from './src/routes/search.js';
import { adminRouter } from './src/routes/admin.js';
import { sellerRouter } from './src/routes/seller.js';
import { marketplaceRouter } from './src/routes/marketplace.js';
import { verificationRouter } from './src/routes/verification.js';
import { paymentRouter } from './src/routes/payments.js';
import { metaAdsRouter } from './src/routes/metaAds.js';
import { mailerRouter } from './src/routes/mailer.js';
import { callRouter } from './src/routes/calls.js';
import { friendRouter } from './src/routes/friends.js';
import { pageRouter } from './src/routes/pages.js';
import { reportRouter } from './src/routes/reports.js';
import { uploadRouter } from './src/routes/upload.js';
import { authMiddleware, adminAuthMiddleware } from './src/middleware/auth.js';
import { wsHub } from './src/websocket/hub.js';
import { renderApiExplorerHtml } from './src/public/docs.js';

dotenv.config();

const app = express();
const PORT = 3000;
const HOST = '0.0.0.0';

// Global Middlewares
app.use(cors({
  origin: '*',
  methods: ['GET', 'POST', 'PUT', 'DELETE', 'OPTIONS', 'PATCH'],
  allowedHeaders: ['Content-Type', 'Authorization', 'X-Requested-With'],
}));

app.use(express.json({ limit: '15mb' }));
app.use(express.urlencoded({ extended: true, limit: '15mb' }));

// Static uploads directory
const uploadsPath = path.join(process.cwd(), 'uploads');
app.use('/uploads', express.static(uploadsPath));

// Health check endpoint (matching original Go backend)
app.get('/ping', (req: Request, res: Response) => {
  res.status(200).json({
    message: 'pong',
    status: 'Connecta Social & Marketplace Backend Online',
    version: '2.0.0',
    meta_ads_active: true,
    gateways: ['MPESA', 'CARD', 'BINANCE'],
    timestamp: new Date().toISOString(),
  });
});

// Interactive API Explorer & UI Playground at Root & Docs
app.get('/', (req: Request, res: Response) => {
  res.setHeader('Content-Type', 'text/html');
  res.send(renderApiExplorerHtml());
});

app.get('/docs', (req: Request, res: Response) => {
  res.setHeader('Content-Type', 'text/html');
  res.send(renderApiExplorerHtml());
});

// Public / Hybrid routes
app.use('/api/auth', authRouter);
app.use('/api/mailer', mailerRouter);
app.use('/api/meta-ads', metaAdsRouter);
app.use('/api/marketplace', marketplaceRouter);
app.use('/api/verification', verificationRouter);
app.use('/api/pages', pageRouter);

// Protected routes (Protected by authMiddleware)
app.use('/api/users', authMiddleware, usersRouter);
app.use('/api/posts', authMiddleware, postsRouter);
app.use('/api/feed', authMiddleware, feedRouter);
app.use('/api/stories', authMiddleware, storiesRouter);
app.use('/api/messenger', authMiddleware, messengerRouter);
app.use('/api/notifications', authMiddleware, notificationsRouter);
app.use('/api/search', authMiddleware, searchRouter);
app.use('/api/upload', authMiddleware, uploadRouter);
app.use('/api/seller', authMiddleware, sellerRouter);
app.use('/api/payments', authMiddleware, paymentRouter);
app.use('/api/calls', authMiddleware, callRouter);
app.use('/api/friendships', authMiddleware, friendRouter);
app.use('/api/blocks', authMiddleware, friendRouter);
app.use('/api/reports', authMiddleware, reportRouter);

// Protected Admin routes
app.use('/api/admin', adminAuthMiddleware, adminRouter);

// 404 Fallback
app.use((req: Request, res: Response) => {
  res.status(404).json({
    success: false,
    error: `Route not found: ${req.method} ${req.path}`,
    code: 404,
  });
});

// Create HTTP server and mount WebSocket Server
const server = http.createServer(app);

const wss = new WebSocketServer({ server, path: '/ws' });
wsHub.init(wss);

server.listen(PORT, HOST, () => {
  console.log(`🚀 Connecta Social & Marketplace Backend Server running on http://${HOST}:${PORT}`);
  console.log(`📡 WebSocket server listening on ws://${HOST}:${PORT}/ws`);
});
