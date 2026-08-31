import { WebSocket, WebSocketServer } from 'ws';
import { IncomingMessage } from 'http';
import { verifyToken } from '../utils/jwt.js';

export interface WSClient {
  ws: WebSocket;
  userId: number;
  username: string;
}

export class WebSocketHub {
  private clients: Map<WebSocket, WSClient> = new Map();
  private userSockets: Map<number, Set<WebSocket>> = new Map();
  public wss: WebSocketServer | null = null;

  public init(wss: WebSocketServer) {
    this.wss = wss;

    wss.on('connection', (ws: WebSocket, req: IncomingMessage) => {
      // Extract token from URL query or Sec-WebSocket-Protocol
      const url = new URL(req.url || '', `http://${req.headers.host || 'localhost'}`);
      const token = url.searchParams.get('token') || (req.headers['sec-websocket-protocol'] as string);

      let userId = 0;
      let username = 'guest';

      if (token) {
        const payload = verifyToken(token);
        if (payload) {
          userId = payload.user_id;
          username = payload.username;
        }
      }

      const client: WSClient = { ws, userId, username };
      this.clients.set(ws, client);

      if (userId > 0) {
        if (!this.userSockets.has(userId)) {
          this.userSockets.set(userId, new Set());
        }
        this.userSockets.get(userId)!.add(ws);
      }

      // Send initial welcome/ready packet
      ws.send(JSON.stringify({
        type: 'CONNECTED',
        message: 'Connected to Connecta Real-Time Hub (WebRTC & Messaging Ready)',
        user_id: userId,
        username,
        timestamp: new Date().toISOString(),
      }));

      ws.on('message', (data: string) => {
        try {
          const parsed = JSON.parse(data.toString());
          this.handleIncoming(client, parsed);
        } catch (e) {
          // ignore malformed packets
        }
      });

      ws.on('close', () => {
        this.clients.delete(ws);
        if (userId > 0 && this.userSockets.has(userId)) {
          const set = this.userSockets.get(userId)!;
          set.delete(ws);
          if (set.size === 0) {
            this.userSockets.delete(userId);
          }
        }
      });
    });
  }

  private handleIncoming(client: WSClient, msg: any) {
    if (msg.type === 'PING') {
      client.ws.send(JSON.stringify({ type: 'PONG', timestamp: Date.now() }));
      return;
    }

    // WebRTC Signaling: CALL_OFFER, CALL_ANSWER, ICE_CANDIDATE, CALL_END
    if (['CALL_OFFER', 'CALL_ANSWER', 'ICE_CANDIDATE', 'CALL_END'].includes(msg.type)) {
      if (msg.target_user_id) {
        this.sendToUser(Number(msg.target_user_id), {
          type: msg.type,
          from_user_id: client.userId,
          from_username: client.username,
          payload: msg.payload || msg.data,
          call_id: msg.call_id,
          timestamp: new Date().toISOString(),
        });
      }
      return;
    }

    if (msg.type === 'TYPING' && msg.conversation_id && msg.recipient_id) {
      this.sendToUser(Number(msg.recipient_id), {
        type: 'TYPING_INDICATOR',
        conversation_id: msg.conversation_id,
        user_id: client.userId,
        username: client.username,
        is_typing: !!msg.is_typing,
      });
    }
  }

  public sendToUser(userId: number, payload: any) {
    const sockets = this.userSockets.get(userId);
    if (!sockets) return;
    const str = JSON.stringify(payload);
    for (const ws of sockets) {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(str);
      }
    }
  }

  public broadcast(payload: any) {
    const str = JSON.stringify(payload);
    for (const [ws] of this.clients) {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(str);
      }
    }
  }
}

export const wsHub = new WebSocketHub();
