import { Router, Request, Response } from 'express';
import { db } from '../db.js';
import { authenticateToken, AuthRequest } from '../middleware/auth.js';
import { sendSuccess, sendError, badRequest, notFound } from '../utils/response.js';

export const metaAdsRouter = Router();

// GET /api/meta-ads/campaigns - Get active Meta Ad banners for feed / marketplace / stories
metaAdsRouter.get('/campaigns', (req: Request, res: Response) => {
  const placement = (req.query.placement as string) || 'FEED';
  const ads = Array.from(db.metaAds.values()).filter(
    (ad) => ad.is_active && (placement === 'ALL' || ad.placement === placement.toUpperCase())
  );
  return sendSuccess(res, { ads });
});

// POST /api/meta-ads/impression - Record impression & increment platform earnings
metaAdsRouter.post('/impression', (req: Request, res: Response) => {
  const { ad_id } = req.body;
  if (!ad_id) return badRequest(res, 'ad_id is required');

  const ad = db.metaAds.get(Number(ad_id));
  if (!ad) return notFound(res, 'Ad campaign not found');

  ad.impressions_count += 1;
  // CPM = Cost Per 1000 Impressions
  const revenueGain = ad.cpm_rate_usd / 1000;
  ad.total_revenue_usd = Number((ad.total_revenue_usd + revenueGain).toFixed(4));

  return sendSuccess(res, {
    message: 'Impression recorded',
    ad_id: ad.id,
    impressions_count: ad.impressions_count,
    total_revenue_usd: ad.total_revenue_usd,
  });
});

// POST /api/meta-ads/click - Record click & increment platform earnings (CPC)
metaAdsRouter.post('/click', (req: Request, res: Response) => {
  const { ad_id } = req.body;
  if (!ad_id) return badRequest(res, 'ad_id is required');

  const ad = db.metaAds.get(Number(ad_id));
  if (!ad) return notFound(res, 'Ad campaign not found');

  ad.clicks_count += 1;
  // CPC = Cost Per Click
  ad.total_revenue_usd = Number((ad.total_revenue_usd + ad.cpc_rate_usd).toFixed(4));

  return sendSuccess(res, {
    message: 'Ad click recorded',
    destination_url: ad.cta_url,
    clicks_count: ad.clicks_count,
    total_revenue_usd: ad.total_revenue_usd,
  });
});

// GET /api/meta-ads/earnings-overview - Platform ad revenue dashboard
metaAdsRouter.get('/earnings-overview', authenticateToken, (_req: AuthRequest, res: Response) => {
  const allAds = Array.from(db.metaAds.values());
  const totalImpressions = allAds.reduce((sum, ad) => sum + ad.impressions_count, 0);
  const totalClicks = allAds.reduce((sum, ad) => sum + ad.clicks_count, 0);
  const totalRevenueUsd = allAds.reduce((sum, ad) => sum + ad.total_revenue_usd, 0);
  const totalRevenueKes = totalRevenueUsd * 130; // 1 USD ~ 130 KES

  return sendSuccess(res, {
    overview: {
      total_impressions: totalImpressions,
      total_clicks: totalClicks,
      average_ctr_percent: totalImpressions > 0 ? Number(((totalClicks / totalImpressions) * 100).toFixed(2)) : 0,
      total_revenue_usd: Number(totalRevenueUsd.toFixed(2)),
      total_revenue_kes: Number(totalRevenueKes.toFixed(2)),
      active_campaigns_count: allAds.filter((a) => a.is_active).length,
    },
    campaigns: allAds,
  });
});

// POST /api/meta-ads/create - Create new Meta ad campaign
metaAdsRouter.post('/create', authenticateToken, (req: AuthRequest, res: Response) => {
  const {
    campaign_name,
    title,
    description,
    media_url,
    cta_url,
    cta_text = 'Learn More',
    placement = 'FEED',
    cpm_rate_usd = 3.20,
    cpc_rate_usd = 0.40,
  } = req.body;

  if (!campaign_name || !title || !media_url || !cta_url) {
    return badRequest(res, 'Campaign name, title, media_url, and cta_url are required');
  }

  const id = db.nextMetaAdId();
  const newAd = {
    id,
    campaign_name,
    title,
    description: description || '',
    media_url,
    cta_url,
    cta_text,
    placement: placement.toUpperCase() as any,
    cpm_rate_usd: Number(cpm_rate_usd),
    cpc_rate_usd: Number(cpc_rate_usd),
    impressions_count: 0,
    clicks_count: 0,
    total_revenue_usd: 0,
    is_active: true,
    created_at: new Date().toISOString(),
  };

  db.metaAds.set(id, newAd);
  return sendSuccess(res, { message: 'Meta Ad Campaign created successfully', ad: newAd }, 201);
});
