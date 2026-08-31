import { Router, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendSuccessWithMessage, badRequest, notFound, unauthorized } from '../utils/response.js';
import { Post, PostMedia, Comment, Like } from '../types.js';

export const postsRouter = Router();

function attachPostMetadata(post: Post, currentUserId?: number) {
  const user = db.users.get(post.user_id);
  const media = db.postMedia.get(post.id) || [];

  // Tagged users
  const taggedUsers = (post.tagged_user_ids || []).map((id) => {
    const u = db.users.get(id);
    return u ? { id: u.id, name: u.name, username: u.username, avatar_url: u.avatar_url } : null;
  }).filter(Boolean);

  // Shared original post
  let sharedPost: any = null;
  if (post.shared_post_id) {
    const orig = db.posts.get(post.shared_post_id);
    if (orig && !orig.is_deleted) {
      sharedPost = attachPostMetadata(orig);
    }
  }

  // Reactions breakdown
  const reactions = Array.from(db.likes.values()).filter((l) => l.post_id === post.id);
  const reactionsSummary: Record<string, number> = {};
  let userReaction: string | null = null;

  for (const r of reactions) {
    const type = (r as any).reaction_type || 'LIKE';
    reactionsSummary[type] = (reactionsSummary[type] || 0) + 1;
    if (currentUserId && r.user_id === currentUserId) {
      userReaction = type;
    }
  }

  // Is saved by current user
  let isSaved = false;
  if (currentUserId) {
    isSaved = Array.from(db.savedPosts.values()).some((sp) => sp.user_id === currentUserId && sp.post_id === post.id);
  }

  return {
    ...post,
    user: user
      ? {
          id: user.id,
          username: user.username,
          name: user.name,
          avatar_url: user.avatar_url,
          verification_status: user.verification_status,
        }
      : null,
    media,
    tagged_users: taggedUsers,
    shared_post: sharedPost,
    reactions_summary: reactionsSummary,
    user_reaction: userReaction,
    is_saved: isSaved,
  };
}

// POST /api/posts - Create post with media & tagging
postsRouter.post('', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const {
    content,
    post_type = 'TEXT',
    visibility = 'PUBLIC',
    media_urls = [],
    tagged_user_ids = [],
    business_page_id = null,
  } = req.body;

  if (!content && (!media_urls || media_urls.length === 0)) {
    return badRequest(res, 'Post content or media is required');
  }

  const postId = db.nextPostId();
  const now = new Date().toISOString();

  const newPost: Post = {
    id: postId,
    user_id: currentUserId,
    business_page_id: business_page_id ? Number(business_page_id) : null,
    post_type,
    content: content || '',
    visibility,
    likes_count: 0,
    comments_count: 0,
    shares_count: 0,
    views_count: 0,
    is_sponsored: false,
    is_deleted: false,
    tagged_user_ids: Array.isArray(tagged_user_ids) ? tagged_user_ids.map(Number) : [],
    created_at: now,
    updated_at: now,
  };

  db.posts.set(postId, newPost);

  if (Array.isArray(media_urls) && media_urls.length > 0) {
    const mediaList: PostMedia[] = media_urls.map((url: string, index: number) => {
      const lower = url.toLowerCase();
      let mediaType: 'IMAGE' | 'VIDEO' | 'AUDIO' = 'IMAGE';
      if (lower.endsWith('.mp4') || lower.endsWith('.mov') || lower.endsWith('.webm')) mediaType = 'VIDEO';
      else if (lower.endsWith('.mp3') || lower.endsWith('.wav')) mediaType = 'AUDIO';

      return {
        id: db.nextMediaId(),
        post_id: postId,
        media_type: mediaType,
        media_url: url,
        sort_order: index,
        created_at: now,
      };
    });
    db.postMedia.set(postId, mediaList);
  }

  // Increment user posts count
  const user = db.users.get(currentUserId);
  if (user) user.posts_count++;

  // Notify tagged users
  for (const taggedId of newPost.tagged_user_ids || []) {
    if (taggedId !== currentUserId) {
      const notifId = db.nextNotifId();
      db.notifications.set(notifId, {
        id: notifId,
        user_id: taggedId,
        actor_user_id: currentUserId,
        type: 'LIKE', // or TAGGED
        title: 'Tagged in a post',
        message: `${user?.name || 'A friend'} tagged you in a new post!`,
        entity_type: 'POST',
        entity_id: postId,
        is_read: false,
        created_at: now,
      });
    }
  }

  return sendSuccessWithMessage(res, 'Post created successfully', attachPostMetadata(newPost, currentUserId), 201);
});

// GET /api/posts - Feed with pagination & block filters
postsRouter.get('', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const page = Math.max(1, parseInt(req.query.page as string, 10) || 1);
  const limit = Math.min(100, Math.max(1, parseInt(req.query.limit as string, 10) || 20));

  // Get blocked user IDs to filter out
  const blockedUserIds = new Set(
    Array.from(db.blocks.values())
      .filter((b) => b.blocker_id === currentUserId || b.blocked_id === currentUserId)
      .map((b) => (b.blocker_id === currentUserId ? b.blocked_id : b.blocker_id))
  );

  const allPosts = Array.from(db.posts.values())
    .filter((p) => !p.is_deleted && !blockedUserIds.has(p.user_id))
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());

  const total = allPosts.length;
  const total_pages = Math.ceil(total / limit);
  const offset = (page - 1) * limit;
  const paginated = allPosts.slice(offset, offset + limit).map((p) => attachPostMetadata(p, currentUserId));

  return sendSuccess(res, {
    posts: paginated,
    pagination: {
      page,
      limit,
      total,
      total_pages,
    },
  });
});

// GET /api/posts/saved/all - Get current user's saved/bookmarked posts
postsRouter.get('/saved/all', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const saved = Array.from(db.savedPosts.values())
    .filter((sp) => sp.user_id === currentUserId)
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
    .map((sp) => {
      const p = db.posts.get(sp.post_id);
      return p && !p.is_deleted ? { saved_id: sp.id, saved_at: sp.created_at, post: attachPostMetadata(p, currentUserId) } : null;
    })
    .filter(Boolean);

  return sendSuccess(res, { saved_posts: saved, total: saved.length });
});

// POST /api/posts/:id/save - Toggle bookmark/save post
postsRouter.post('/:id/save', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const postId = parseInt(req.params.id, 10);
  if (isNaN(postId)) return badRequest(res, 'Invalid post ID');

  const post = db.posts.get(postId);
  if (!post || post.is_deleted) return notFound(res, 'Post not found');

  const existing = Array.from(db.savedPosts.values()).find(
    (sp) => sp.user_id === currentUserId && sp.post_id === postId
  );

  if (existing) {
    db.savedPosts.delete(existing.id);
    return sendSuccess(res, { message: 'Post removed from saved collection', is_saved: false });
  }

  const sId = db.nextSavedPostId();
  db.savedPosts.set(sId, {
    id: sId,
    user_id: currentUserId,
    post_id: postId,
    created_at: new Date().toISOString(),
  });

  return sendSuccess(res, { message: 'Post saved to your collection', is_saved: true }, 201);
});

// POST /api/posts/:id/share - Share a post to timeline
postsRouter.post('/:id/share', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const postId = parseInt(req.params.id, 10);
  if (isNaN(postId)) return badRequest(res, 'Invalid post ID');

  const originalPost = db.posts.get(postId);
  if (!originalPost || originalPost.is_deleted) return notFound(res, 'Original post not found');

  const { content = '', visibility = 'PUBLIC' } = req.body;
  const now = new Date().toISOString();
  const newPostId = db.nextPostId();

  const sharedPost: Post = {
    id: newPostId,
    user_id: currentUserId,
    business_page_id: null,
    post_type: 'TEXT',
    content,
    visibility,
    likes_count: 0,
    comments_count: 0,
    shares_count: 0,
    views_count: 0,
    is_sponsored: false,
    is_deleted: false,
    shared_post_id: originalPost.id,
    created_at: now,
    updated_at: now,
  };

  db.posts.set(newPostId, sharedPost);
  originalPost.shares_count = (originalPost.shares_count || 0) + 1;

  const user = db.users.get(currentUserId);
  if (user) user.posts_count++;

  // Notify original post author
  if (originalPost.user_id !== currentUserId) {
    const notifId = db.nextNotifId();
    db.notifications.set(notifId, {
      id: notifId,
      user_id: originalPost.user_id,
      actor_user_id: currentUserId,
      type: 'LIKE',
      title: 'Post Shared',
      message: `${user?.name || 'Someone'} shared your post!`,
      entity_type: 'POST',
      entity_id: newPostId,
      is_read: false,
      created_at: now,
    });
  }

  return sendSuccessWithMessage(res, 'Post shared to timeline successfully', attachPostMetadata(sharedPost, currentUserId), 201);
});

// GET /api/posts/:id
postsRouter.get('/:id', authenticateToken, (req: AuthRequest, res: Response) => {
  const postId = parseInt(req.params.id, 10);
  if (isNaN(postId)) return badRequest(res, 'Invalid post ID');

  const post = db.posts.get(postId);
  if (!post || post.is_deleted) {
    return notFound(res, 'Post not found');
  }

  post.views_count++;
  return sendSuccess(res, attachPostMetadata(post, req.user?.id));
});

// PUT /api/posts/:id
postsRouter.put('/:id', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const postId = parseInt(req.params.id, 10);
  if (isNaN(postId)) return badRequest(res, 'Invalid post ID');

  const post = db.posts.get(postId);
  if (!post || post.is_deleted) {
    return notFound(res, 'Post not found');
  }

  if (post.user_id !== currentUserId && req.user!.account_type !== 'ADMIN') {
    return unauthorized(res, "You don't have permission to update this post");
  }

  const { content, visibility } = req.body;
  if (content !== undefined) post.content = content;
  if (visibility !== undefined) post.visibility = visibility;
  post.updated_at = new Date().toISOString();

  return sendSuccessWithMessage(res, 'Post updated successfully', attachPostMetadata(post, currentUserId));
});

// DELETE /api/posts/:id
postsRouter.delete('/:id', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const postId = parseInt(req.params.id, 10);
  if (isNaN(postId)) return badRequest(res, 'Invalid post ID');

  const post = db.posts.get(postId);
  if (!post || post.is_deleted) {
    return notFound(res, 'Post not found');
  }

  if (post.user_id !== currentUserId && req.user!.account_type !== 'ADMIN') {
    return unauthorized(res, "You don't have permission to delete this post");
  }

  post.is_deleted = true;
  post.updated_at = new Date().toISOString();

  const user = db.users.get(post.user_id);
  if (user && user.posts_count > 0) user.posts_count--;

  return sendSuccessWithMessage(res, 'Post deleted successfully');
});

// POST /api/posts/:id/comments
postsRouter.post('/:id/comments', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const postId = parseInt(req.params.id, 10);
  if (isNaN(postId)) return badRequest(res, 'Invalid post ID');

  const post = db.posts.get(postId);
  if (!post || post.is_deleted) return notFound(res, 'Post not found');

  const { content, parent_id = null } = req.body;
  if (!content) return badRequest(res, 'Comment content required');

  const commentId = db.nextCommentId();
  const now = new Date().toISOString();

  const comment: Comment = {
    id: commentId,
    post_id: postId,
    user_id: currentUserId,
    parent_id: parent_id ? parseInt(parent_id, 10) : null,
    content,
    likes: 0,
    replies_count: 0,
    is_deleted: false,
    created_at: now,
    updated_at: now,
  };

  db.comments.set(commentId, comment);
  post.comments_count++;

  if (comment.parent_id) {
    const parent = db.comments.get(comment.parent_id);
    if (parent) parent.replies_count++;
  }

  // Notification for post author
  if (post.user_id !== currentUserId) {
    const author = db.users.get(currentUserId);
    const notifId = db.nextNotifId();
    db.notifications.set(notifId, {
      id: notifId,
      user_id: post.user_id,
      actor_user_id: currentUserId,
      type: 'COMMENT',
      title: 'New Comment',
      message: `${author?.name || 'Someone'} commented: "${content.slice(0, 30)}..."`,
      entity_type: 'POST',
      entity_id: postId,
      is_read: false,
      created_at: now,
    });
  }

  const user = db.users.get(currentUserId);
  return sendSuccessWithMessage(res, 'Comment created successfully', {
    ...comment,
    user: user ? { id: user.id, username: user.username, name: user.name, avatar_url: user.avatar_url } : null,
  }, 201);
});

// GET /api/posts/:id/comments
postsRouter.get('/:id/comments', authenticateToken, (req: AuthRequest, res: Response) => {
  const postId = parseInt(req.params.id, 10);
  if (isNaN(postId)) return badRequest(res, 'Invalid post ID');

  const comments = Array.from(db.comments.values())
    .filter((c) => c.post_id === postId && !c.parent_id && !c.is_deleted)
    .sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime())
    .map((c) => {
      const u = db.users.get(c.user_id);
      const replies = Array.from(db.comments.values())
        .filter((r) => r.parent_id === c.id && !r.is_deleted)
        .map((r) => ({
          ...r,
          user: db.users.get(r.user_id),
        }));

      return {
        ...c,
        user: u ? { id: u.id, username: u.username, name: u.name, avatar_url: u.avatar_url } : null,
        replies,
      };
    });

  return sendSuccess(res, { comments, total: comments.length });
});

// POST /api/posts/:id/like - Multi-reactions (LIKE, LOVE, HAHA, WOW, SAD, ANGRY)
postsRouter.post('/:id/like', authenticateToken, (req: AuthRequest, res: Response) => {
  const currentUserId = req.user!.id;
  const postId = parseInt(req.params.id, 10);
  if (isNaN(postId)) return badRequest(res, 'Invalid post ID');

  const post = db.posts.get(postId);
  if (!post || post.is_deleted) return notFound(res, 'Post not found');

  const reaction_type = (req.body.reaction_type || 'LIKE').toUpperCase();
  const validReactions = ['LIKE', 'LOVE', 'HAHA', 'WOW', 'SAD', 'ANGRY'];
  const finalReaction = validReactions.includes(reaction_type) ? reaction_type : 'LIKE';

  let existingLikeId: number | null = null;
  for (const [id, like] of db.likes) {
    if (like.post_id === postId && like.user_id === currentUserId) {
      existingLikeId = id;
      break;
    }
  }

  const now = new Date().toISOString();

  if (existingLikeId) {
    const existing = db.likes.get(existingLikeId)!;
    if ((existing as any).reaction_type === finalReaction) {
      // Toggle off
      db.likes.delete(existingLikeId);
      if (post.likes_count > 0) post.likes_count--;
      return sendSuccessWithMessage(res, 'Reaction removed', { is_liked: false });
    } else {
      (existing as any).reaction_type = finalReaction;
      return sendSuccessWithMessage(res, `Reaction changed to ${finalReaction}`, {
        is_liked: true,
        reaction_type: finalReaction,
      });
    }
  }

  const likeId = db.nextLikeId();
  const newLike: any = {
    id: likeId,
    post_id: postId,
    user_id: currentUserId,
    reaction_type: finalReaction,
    created_at: now,
  };

  db.likes.set(likeId, newLike);
  post.likes_count++;

  // Notify author
  if (post.user_id !== currentUserId) {
    const author = db.users.get(currentUserId);
    const notifId = db.nextNotifId();
    db.notifications.set(notifId, {
      id: notifId,
      user_id: post.user_id,
      actor_user_id: currentUserId,
      type: 'LIKE',
      title: 'New Reaction',
      message: `${author?.name || 'Someone'} reacted ${finalReaction} to your post.`,
      entity_type: 'POST',
      entity_id: postId,
      is_read: false,
      created_at: now,
    });
  }

  return sendSuccessWithMessage(res, `Reacted with ${finalReaction}`, {
    is_liked: true,
    reaction_type: finalReaction,
  });
});
