import { Router, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendSuccessWithMessage, badRequest, notFound, unauthorized } from '../utils/response.js';
import { wsHub } from '../websocket/hub.js';
import { Conversation, Message } from '../types.js';

export const messengerRouter = Router();

// GET /api/messenger/conversations
messengerRouter.get('/conversations', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;

  const userConvIds = new Set(
    db.conversationMembers.filter((m) => m.user_id === currentUserId).map((m) => m.conversation_id)
  );

  const conversations = Array.from(db.conversations.values())
    .filter((c) => userConvIds.has(c.id))
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
    .map((c) => {
      // Find other members
      const members = db.conversationMembers
        .filter((m) => m.conversation_id === c.id)
        .map((m) => {
          const u = db.users.get(m.user_id);
          return u
            ? {
                id: u.id,
                username: u.username,
                name: u.name,
                avatar_url: u.avatar_url,
                verification_status: u.verification_status,
                role: m.role,
              }
            : null;
        })
        .filter(Boolean);

      // Find last message
      const msgs = Array.from(db.messages.values())
        .filter((m) => m.conversation_id === c.id && !m.is_deleted)
        .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());

      const lastMessage = msgs.length > 0 ? msgs[0] : null;

      return {
        ...c,
        members,
        last_message: lastMessage,
      };
    });

  return sendSuccess(res, { conversations, total: conversations.length });
});

// POST /api/messenger/conversations
messengerRouter.post('/conversations', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const { participant_ids = [], type = 'DIRECT', name = '' } = req.body;

  const allParticipantIds = Array.from(
    new Set([currentUserId, ...participant_ids.map((id: any) => parseInt(id, 10))])
  );

  if (type === 'DIRECT' && allParticipantIds.length === 2) {
    const otherId = allParticipantIds.find((id) => id !== currentUserId)!;
    // Check if direct conversation already exists
    for (const [, conv] of db.conversations) {
      if (conv.type === 'DIRECT') {
        const memberIds = db.conversationMembers
          .filter((m) => m.conversation_id === conv.id)
          .map((m) => m.user_id);
        if (memberIds.includes(currentUserId) && memberIds.includes(otherId) && memberIds.length === 2) {
          return sendSuccess(res, { conversation: conv, is_existing: true });
        }
      }
    }
  }

  const convId = db.nextConvId();
  const now = new Date().toISOString();

  const conversation: Conversation = {
    id: convId,
    type,
    name: name || undefined,
    created_by: currentUserId,
    created_at: now,
  };

  db.conversations.set(convId, conversation);

  for (const userId of allParticipantIds) {
    db.conversationMembers.push({
      conversation_id: convId,
      user_id: userId,
      role: userId === currentUserId ? 'ADMIN' : 'MEMBER',
      joined_at: now,
    });
  }

  return sendSuccessWithMessage(res, 'Conversation created successfully', {
    conversation,
    participant_ids: allParticipantIds,
  }, 201);
});

// GET /api/messenger/conversations/:id/messages
messengerRouter.get('/conversations/:id/messages', authenticateToken, (req: AuthRequest, res: Response) => {
  const convId = parseInt(req.params.id, 10);
  if (isNaN(convId)) return badRequest(res, 'Invalid conversation ID');

  const page = Math.max(1, parseInt(req.query.page as string, 10) || 1);
  const limit = Math.min(100, Math.max(1, parseInt(req.query.limit as string, 10) || 40));

  const allMsgs = Array.from(db.messages.values())
    .filter((m) => m.conversation_id === convId && !m.is_deleted)
    .sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime());

  const total = allMsgs.length;
  const offset = (page - 1) * limit;
  const paginated = allMsgs.slice(offset, offset + limit).map((m) => {
    const sender = db.users.get(m.sender_id);
    return {
      ...m,
      sender: sender
        ? {
            id: sender.id,
            username: sender.username,
            name: sender.name,
            avatar_url: sender.avatar_url,
            verification_status: sender.verification_status,
          }
        : null,
    };
  });

  return sendSuccess(res, {
    messages: paginated,
    pagination: {
      page,
      limit,
      total,
      total_pages: Math.ceil(total / limit),
    },
  });
});

// POST /api/messenger/conversations/:id/messages - Send Text, Voice Note, Media
messengerRouter.post('/conversations/:id/messages', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const convId = parseInt(req.params.id, 10);
  if (isNaN(convId)) return badRequest(res, 'Invalid conversation ID');

  const conv = db.conversations.get(convId);
  if (!conv) return notFound(res, 'Conversation not found');

  const {
    message_text = '',
    message_type = 'TEXT', // 'TEXT' | 'VOICE' | 'IMAGE' | 'VIDEO' | 'FILE'
    reply_to_message_id = null,
    media_url = '',
    media_urls = [],
    audio_duration = 0,
  } = req.body;

  const msgId = db.nextMsgId();
  const now = new Date().toISOString();

  let finalType = message_type;
  if (audio_duration > 0 || message_type === 'VOICE') finalType = 'VOICE';
  else if (media_url || (Array.isArray(media_urls) && media_urls.length > 0)) finalType = 'IMAGE';

  const message: Message = {
    id: msgId,
    conversation_id: convId,
    sender_id: currentUserId,
    message_type: finalType as any,
    message_text: message_text || '',
    reply_to_message_id: reply_to_message_id ? parseInt(reply_to_message_id, 10) : null,
    media_url: media_url || (media_urls.length > 0 ? media_urls[0] : undefined),
    media_urls: Array.isArray(media_urls) && media_urls.length > 0 ? media_urls : media_url ? [media_url] : [],
    audio_duration: Number(audio_duration) || 0,
    status: 'SENT',
    is_deleted: false,
    created_at: now,
  };

  db.messages.set(msgId, message);
  conv.last_message_id = msgId;
  conv.last_message_at = now;

  const sender = db.users.get(currentUserId);
  const enrichedMessage = {
    ...message,
    sender: sender
      ? {
          id: sender.id,
          username: sender.username,
          name: sender.name,
          avatar_url: sender.avatar_url,
          verification_status: sender.verification_status,
        }
      : null,
  };

  // Broadcast to members via WebSocket
  const memberIds = db.conversationMembers
    .filter((m) => m.conversation_id === convId && m.user_id !== currentUserId)
    .map((m) => m.user_id);

  for (const memberId of memberIds) {
    wsHub.sendToUser(memberId, {
      type: 'NEW_MESSAGE',
      conversation_id: convId,
      message: enrichedMessage,
    });
  }

  return sendSuccessWithMessage(res, 'Message sent successfully', enrichedMessage, 201);
});

// POST /api/messenger/conversations/:id/typing
messengerRouter.post('/conversations/:id/typing', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const convId = parseInt(req.params.id, 10);
  const { is_typing = true } = req.body;

  const memberIds = db.conversationMembers
    .filter((m) => m.conversation_id === convId && m.user_id !== currentUserId)
    .map((m) => m.user_id);
  const sender = db.users.get(currentUserId);

  for (const recipientId of memberIds) {
    wsHub.sendToUser(recipientId, {
      type: 'TYPING_INDICATOR',
      conversation_id: convId,
      user_id: currentUserId,
      username: sender?.username || 'user',
      is_typing: !!is_typing,
    });
  }

  return sendSuccess(res, { status: 'ok' });
});
