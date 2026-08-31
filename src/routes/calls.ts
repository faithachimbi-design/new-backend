import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';
import { wsHub } from '../websocket/hub.js';

export const callRouter = Router();

// POST /api/calls/initiate - Start a voice or video call
callRouter.post('/initiate', authenticateToken, (req: AuthRequest, res: Response) => {
  const callerId = req.user!.id;
  const { receiver_id, call_type = 'AUDIO' } = req.body;

  if (!receiver_id) return badRequest(res, 'receiver_id is required');
  if (callerId === Number(receiver_id)) return badRequest(res, 'Cannot call yourself');

  const receiver = db.users.get(Number(receiver_id));
  if (!receiver) return notFound(res, 'User to call was not found');

  const callId = `call_${Date.now()}_${Math.floor(1000 + Math.random() * 9000)}`;
  const now = new Date().toISOString();

  const session = {
    id: callId,
    caller_id: callerId,
    receiver_id: Number(receiver_id),
    call_type: call_type.toUpperCase() as any,
    status: 'RINGING' as const,
    started_at: now,
  };

  db.calls.set(callId, session);

  // Broadcast WebRTC call notification to receiver via WebSocket
  wsHub.sendToUser(Number(receiver_id), {
    type: 'INCOMING_CALL',
    payload: {
      call_id: callId,
      call_type: session.call_type,
      caller: {
        id: req.user!.id,
        name: req.user!.name,
        username: req.user!.username,
        avatar_url: req.user!.avatar_url,
      },
      timestamp: now,
    },
  });

  return sendSuccess(res, {
    message: `${session.call_type} call ringing...`,
    call: session,
    receiver: { id: receiver.id, name: receiver.name, avatar_url: receiver.avatar_url },
  }, 201);
});

// POST /api/calls/respond - Answer or reject/end call
callRouter.post('/respond', authenticateToken, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const { call_id, action } = req.body; // action: 'ACCEPT' | 'DECLINE' | 'END'

  if (!call_id || !action) return badRequest(res, 'call_id and action are required');

  const call = db.calls.get(call_id);
  if (!call) return notFound(res, 'Call session not found');

  const now = new Date().toISOString();
  const otherUserId = call.caller_id === userId ? call.receiver_id : call.caller_id;

  if (action === 'ACCEPT') {
    call.status = 'ACCEPTED';
    wsHub.sendToUser(otherUserId, {
      type: 'CALL_ACCEPTED',
      payload: { call_id, user_id: userId },
    });
  } else if (action === 'DECLINE') {
    call.status = 'DECLINED';
    call.ended_at = now;
    wsHub.sendToUser(otherUserId, {
      type: 'CALL_DECLINED',
      payload: { call_id, user_id: userId },
    });
  } else if (action === 'END') {
    call.status = 'ENDED';
    call.ended_at = now;
    call.duration_seconds = Math.round((new Date(now).getTime() - new Date(call.started_at).getTime()) / 1000);
    wsHub.sendToUser(otherUserId, {
      type: 'CALL_ENDED',
      payload: { call_id, duration: call.duration_seconds },
    });
  }

  return sendSuccess(res, { message: `Call ${action.toLowerCase()}ed`, call });
});

// GET /api/calls/history - Get call logs
callRouter.get('/history', authenticateToken, (req: AuthRequest, res: Response) => {
  const userId = req.user!.id;
  const list = Array.from(db.calls.values())
    .filter((c) => c.caller_id === userId || c.receiver_id === userId)
    .sort((a, b) => new Date(b.started_at).getTime() - new Date(a.started_at).getTime())
    .map((c) => ({
      ...c,
      caller: db.users.get(c.caller_id),
      receiver: db.users.get(c.receiver_id),
    }));

  return sendSuccess(res, { calls: list });
});
