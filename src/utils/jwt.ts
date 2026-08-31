import jwt from 'jsonwebtoken';

const JWT_SECRET = process.env.JWT_SECRET || 'connecta_jwt_super_secret_key_change_in_production_2026';
const ACCESS_EXPIRY = '24h';
const REFRESH_EXPIRY = '7d';

export interface TokenPayload {
  user_id: number;
  username: string;
  email: string;
  account_type?: string;
}

// In-memory blacklist for revoked tokens
export const tokenBlacklist = new Set<string>();
export const refreshTokenStore = new Map<string, number>(); // token -> userId

export function generateTokenPair(userId: number, username: string, email: string, accountType = 'REGULAR') {
  const payload: TokenPayload = {
    user_id: userId,
    username,
    email,
    account_type: accountType,
  };

  const accessToken = jwt.sign(payload, JWT_SECRET, { expiresIn: ACCESS_EXPIRY });
  const refreshToken = jwt.sign(payload, JWT_SECRET, { expiresIn: REFRESH_EXPIRY });

  refreshTokenStore.set(refreshToken, userId);

  return { accessToken, refreshToken };
}

export function generateAccessToken(userId: number, username: string, email: string, accountType = 'REGULAR') {
  const payload: TokenPayload = {
    user_id: userId,
    username,
    email,
    account_type: accountType,
  };

  return jwt.sign(payload, JWT_SECRET, { expiresIn: ACCESS_EXPIRY });
}

export function verifyToken(token: string): TokenPayload | null {
  if (tokenBlacklist.has(token)) {
    return null;
  }

  try {
    const decoded = jwt.verify(token, JWT_SECRET) as TokenPayload;
    return decoded;
  } catch (err) {
    return null;
  }
}

export function revokeToken(token: string) {
  tokenBlacklist.add(token);
}

export function removeRefreshToken(token: string) {
  refreshTokenStore.delete(token);
}
