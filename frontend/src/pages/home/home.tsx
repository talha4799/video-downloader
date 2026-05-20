// oxlint-disable no-unused-vars
// src/pages/Home.tsx
import { useState, useRef, useEffect, useCallback } from 'react';
import { Toaster, toast } from 'sonner';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Play, List, RefreshCw, Trash2, Download, Eye, 
  Square, Loader2, CheckCircle, AlertCircle,
} from 'lucide-react';
import '@/styles/vdl.css';

// ============== Types ==============
interface VideoInfo {
  id: string;
  title: string;
  url: string;
  platform: string;
  quality: string;
  format: string;
  status: 'pending' | 'downloading' | 'completed' | 'failed';
  file_size?: number;
  duration?: number;
  error?: string;
  thumbnail?: string;
  description?: string;
  formats?: Array<{ quality: string; format: string }>;
  progress?: number; // 0-100 for progress bar
}

interface ApiResponse<T = any> {
  success: boolean;
  data?: T;
  message?: string;
  count?: number;
}

// ============== Main Component ==============
export default function Home() {
  const [baseUrl, setBaseUrl] = useState('http://localhost:8081');
  const [activeTab, setActiveTab] = useState('download');

  // Unified download state (combines info + download)
  const [downloadUrl, setDownloadUrl] = useState('');
  const [downloadQuality, setDownloadQuality] = useState('best');
  const [downloadFormat, setDownloadFormat] = useState('mp4');
  const [audioOnly, setAudioOnly] = useState(false);
  
  // Loading states
  const [isFetchingInfo, setIsFetchingInfo] = useState(false);
  const [isDownloading, setIsDownloading] = useState(false);
  
  // Video data
  const [videoInfo, setVideoInfo] = useState<VideoInfo | null>(null);
  const [downloadProgress, setDownloadProgress] = useState(0);
  const [downloadError, setDownloadError] = useState<string | null>(null);
  
  // Polling
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null);

  // List state
  const [listStatusFilter, setListStatusFilter] = useState('');
  const [listData, setListData] = useState<VideoInfo[]>([]);
  const [listCount, setListCount] = useState(0);
  const [listLoading, setListLoading] = useState(false);

  // Get/Poll state (for manual lookup)
  const [getVideoId, setGetVideoId] = useState('');
  const [getResponse, setGetResponse] = useState<ApiResponse<VideoInfo> | null>(null);
  const [isManualPolling, setIsManualPolling] = useState(false);
  const manualPollRef = useRef<ReturnType<typeof setInterval> | null>(null);

  // Delete state
  const [deleteVideoId, setDeleteVideoId] = useState('');
  const [deleteLoading, setDeleteLoading] = useState(false);

  // ============== Helpers ==============
  const getFullUrl = useCallback((path: string) => {
    const cleanBase = baseUrl.replace(/\/$/, '');
    return `${cleanBase}${path}`;
  }, [baseUrl]);

  const apiFetch = useCallback(async <T = any>(
    method: string, 
    path: string, 
    body?: any
  ): Promise<{ data: ApiResponse<T>; status: number }> => {
    const options: RequestInit = {
      method,
      headers: { 'Content-Type': 'application/json' },
    };
    if (body) options.body = JSON.stringify(body);

    try {
      const res = await fetch(getFullUrl(path), options);
      const data = await res.json().catch(() => ({}));
      return { data, status: res.status };
    } catch (error) {
      return { 
        data: { success: false, message: (error as Error).message }, 
        status: 0 
      };
    }
  }, [getFullUrl]);

  const getFileUrl = useCallback((id: string) => {
    return getFullUrl(`/api/v1/videos/${id}/file`);
  }, [getFullUrl]);

  const showToast = (message: string, type: 'success' | 'error' | 'info' = 'info') => {
    if (type === 'success') toast.success(message);
    else if (type === 'error') toast.error(message);
    else toast.info(message);
  };

  // ============== Unified Download Flow ==============
  
  // Step 1: Fetch video info AND start download in one action
  const handleDownload = async () => {
    if (!downloadUrl.trim()) {
      showToast('URL is required', 'error');
      return;
    }

    // Reset states
    setIsFetchingInfo(true);
    setIsDownloading(false);
    setVideoInfo(null);
    setDownloadProgress(0);
    setDownloadError(null);

    // Clear existing poll
    if (pollRef.current) {
      clearInterval(pollRef.current);
      pollRef.current = null;
    }

    try {
      // First: Fetch video metadata
      const { data: infoData } = await apiFetch(
        'GET', 
        `/api/v1/videos/info?url=${encodeURIComponent(downloadUrl)}`
      );

      if (!infoData.success || !infoData.data) {
        throw new Error(infoData.message || 'Failed to fetch video info');
      }

      // Show the info card immediately
      setVideoInfo(infoData.data as VideoInfo);
      setIsFetchingInfo(false);

      // Second: Start the download
      const { data: dlData } = await apiFetch('POST', '/api/v1/videos/download', {
        url: downloadUrl,
        quality: downloadQuality,
        format: downloadFormat,
        audio_only: audioOnly,
      });

      if (!dlData.success || !dlData.data?.id) {
        throw new Error(dlData.message || 'Failed to start download');
      }

      // Update video info with download ID and start polling
      setVideoInfo(prev => prev ? { ...prev, id: dlData.data.id, status: 'pending' } : null);
      setIsDownloading(true);
      
      // Start polling for progress
      startProgressPolling(dlData.data.id);
      
      showToast('Download started!', 'success');

    } catch (error) {
      setIsFetchingInfo(false);
      setIsDownloading(false);
      setDownloadError((error as Error).message);
      showToast(`Error: ${(error as Error).message}`, 'error');
    }
  };

  // Poll for download progress with simulated progress bar
  const startProgressPolling = (id: string) => {
    const poll = async () => {
      try {
        const { data } = await apiFetch<VideoInfo>('GET', `/api/v1/videos/${id}`);
        
        if (data.data) {
          setVideoInfo(prev => prev ? { ...prev, ...data.data } : null);
          
          // Simulate progress bar based on status
          if (data.data.status === 'pending') {
            setDownloadProgress(10);
          } else if (data.data.status === 'downloading') {
            // Simulate gradual progress (server should ideally send actual progress)
            setDownloadProgress(prev => Math.min(prev + Math.random() * 15, 95));
          } else if (data.data.status === 'completed') {
            setDownloadProgress(100);
            setIsDownloading(false);
            if (pollRef.current) clearInterval(pollRef.current);
            showToast('✓ Download complete!', 'success');
          } else if (data.data.status === 'failed') {
            setIsDownloading(false);
            setDownloadError(data.data.error || 'Download failed');
            if (pollRef.current) clearInterval(pollRef.current);
            showToast('Download failed', 'error');
          }
        }
      } catch (error) {
        console.error('Poll error:', error);
      }
    };

    poll(); // immediate first poll
    pollRef.current = setInterval(poll, 2000); // poll every 2 seconds
  };

  // ============== Manual Get/Poll (for existing IDs) ==============
  const getVideo = async () => {
    if (!getVideoId.trim()) {
      showToast('Video ID is required', 'error');
      return;
    }
    try {
      const { data } = await apiFetch<VideoInfo>('GET', `/api/v1/videos/${getVideoId}`);
      setGetResponse(data);
      if (data.data) setVideoInfo(data.data); // Also show in main info card
    } catch (error) {
      setGetResponse({ success: false, message: (error as Error).message });
    }
  };

  const toggleManualPolling = () => {
    if (!getVideoId.trim()) {
      showToast('Enter a Video ID first', 'error');
      return;
    }
    if (isManualPolling) {
      if (manualPollRef.current) clearInterval(manualPollRef.current);
      setIsManualPolling(false);
    } else {
      setIsManualPolling(true);
      getVideo();
      manualPollRef.current = setInterval(async () => {
        await getVideo();
        if (getResponse?.data?.status === 'completed' || getResponse?.data?.status === 'failed') {
          if (manualPollRef.current) clearInterval(manualPollRef.current);
          setIsManualPolling(false);
        }
      }, 3000);
    }
  };

  // ============== List Videos ==============
  const listVideos = async () => {
    setListLoading(true);
    const path = listStatusFilter ? `/api/v1/videos?status=${listStatusFilter}` : '/api/v1/videos';
    try {
      const { data } = await apiFetch<{ data: VideoInfo[] }>('GET', path);
      setListCount((data as any).count ?? 0);
      setListData((data as unknown as { data: VideoInfo[] }).data || []);
    } catch (error) {
      console.error('List error:', error);
    } finally {
      setListLoading(false);
    }
  };

  // ============== Delete ==============

  // ============== Cleanup ==============
  useEffect(() => {
    return () => {
      if (pollRef.current) clearInterval(pollRef.current);
      if (manualPollRef.current) clearInterval(manualPollRef.current);
    };
  }, []);

  // ============== Render Helpers ==============
  const renderStatusBadge = (status: string) => (
    <span className={`vdl-vid-status vdl-vid-status-${status}`}>{status}</span>
  );

  const renderVideoItem = (video: VideoInfo) => {
    const fileSize = video.file_size ? `${(video.file_size / 1024 / 1024).toFixed(1)} MB` : '';
    const duration = video.duration ? `${Math.floor(video.duration / 60)}m ${video.duration % 60}s` : '';

    return (
      <div key={video.id} className="vdl-video-item">
        <div>
          <div className="vdl-video-title" title={video.title || video.url}>
            {video.title || video.url}
          </div>
          <div className="vdl-video-meta">
            <span className="platform">{video.platform || '—'}</span>
            {renderStatusBadge(video.status)}
            {duration && <span>⏱ {duration}</span>}
            {fileSize && <span>{fileSize}</span>}
            <span>{video.quality} · {video.format}</span>
          </div>
        </div>
        <div className="vdl-video-actions">
          {video.status === 'completed' && (
            <button 
              className="vdl-btn vdl-btn-ghost vdl-btn-sm"
              onClick={() => window.open(getFileUrl(video.id), '_blank')}
              title="Download file"
            >
              <Download className="h-3 w-3" />
            </button>
          )}
          <button className="vdl-btn vdl-btn-ghost vdl-btn-sm" onClick={() => {
            setGetVideoId(video.id);
            setActiveTab('get');
            getVideo();
          }} title="View details">
            <Eye className="h-3 w-3" />
          </button>
          <button className="vdl-btn vdl-btn-danger vdl-btn-sm" onClick={() => {
            setDeleteVideoId(video.id);
            setActiveTab('delete');
          }} title="Delete">
            <Trash2 className="h-3 w-3" />
          </button>
        </div>
      </div>
    );
  };

  // ============== Progress Bar Component ==============
  const ProgressBar = ({ progress, status }: { progress: number; status: string }) => {
    const getColor = () => {
      if (status === 'failed') return 'var(--vd-danger)';
      if (status === 'completed') return 'var(--vd-success)';
      if (status === 'downloading') return 'var(--vd-accent2)';
      return 'var(--vd-pending)';
    };

    return (
      <div className="vdl-mt-4">
        <div className="vdl-flex vdl-items-center vdl-gap-2 vdl-mb-2">
          {status === 'completed' ? (
            <CheckCircle className="h-4 w-4 vdl-text-success" />
          ) : status === 'failed' ? (
            <AlertCircle className="h-4 w-4 vdl-text-danger" />
          ) : (
            <Loader2 className="h-4 w-4 vdl-text-accent animate-spin" />
          )}
          <span className="vdl-text-xs vdl-text-muted vdl-uppercase vdl-tracking-wide">
            {status === 'completed' ? 'Complete' : 
             status === 'failed' ? 'Failed' : 
             status === 'downloading' ? 'Downloading' : 'Preparing...'}
          </span>
          <span className="vdl-text-xs vdl-text-muted ml-auto">{Math.round(progress)}%</span>
        </div>
        <div className="h-2 w-full rounded-full bg-(--vd-border) overflow-hidden">
          <div 
            className="h-full rounded-full transition-all duration-300 ease-out"
            style={{ 
              width: `${progress}%`, 
              backgroundColor: getColor(),
              boxShadow: status === 'completed' ? '0 0 10px var(--vd-success)' : 
                         status === 'downloading' ? '0 0 10px var(--vd-accent2)' : 'none'
            }}
          />
        </div>
      </div>
    );
  };

  // ============== Info Card (Reusable) ==============
  const InfoCard = ({ info, showActions = true }: { info: VideoInfo; showActions?: boolean }) => {
    const duration = info.duration ? `${Math.floor(info.duration/60)}m ${info.duration%60}s` : 'N/A';
    const fileSize = info.file_size ? `${(info.file_size / 1024 / 1024).toFixed(1)} MB` : '';

    return (
      <div className="vdl-info-card">
        {info.thumbnail ? (
          <img 
            className="vdl-info-thumb" 
            src={info.thumbnail} 
            alt="thumbnail"
            onError={(e) => (e.currentTarget.style.display = 'none')}
          />
        ) : (
          <div className="vdl-info-thumb-placeholder">🎬</div>
        )}
        <div className="min-w-0">
          <div className="vdl-info-title truncate" title={info.title}>
            {info.title || 'Untitled'}
          </div>
          <div className="vdl-info-meta">
            <span className="platform">{info.platform || '—'}</span>
            {renderStatusBadge(info.status)}
            <span>⏱ {duration}</span>
            {fileSize && <span>{fileSize}</span>}
            <span>{info.quality} · {info.format}</span>
          </div>
          {info.description && (
            <div className="vdl-text-xs vdl-text-muted vdl-mt-3 line-clamp-2">
              {info.description}
            </div>
          )}
          
          {/* Progress Bar - Only show during download */}
          {(isDownloading || info.status === 'completed' || info.status === 'failed') && (
            <ProgressBar progress={downloadProgress} status={info.status} />
          )}
          
          {/* ✅ Download Button - Appears automatically when complete */}
          {showActions && info.status === 'completed' && (
            <button
              className="vdl-btn vdl-btn-primary vdl-mt-4 w-full"
              onClick={() => window.open(getFileUrl(info.id), '_blank')}
            >
              <Download className="h-4 w-4" /> Download File
            </button>
          )}
          
          {/* Error Message */}
          {info.status === 'failed' && info.error && (
            <div className="vdl-text-danger vdl-text-xs vdl-mt-3 flex items-center gap-2">
              <AlertCircle className="h-3 w-3" />
              {info.error}
            </div>
          )}
        </div>
      </div>
    );
  };

  // ============== JSX ==============
  return (
    <div className="vdl-app">
      <Toaster position="bottom-right" theme="dark" richColors />

      <div className="max-w-3xl mx-auto px-6 pb-20 pt-8">
        {/* Header */}
        <header className="vdl-header">
          <div className="vdl-logo">VDL<span>.</span></div>
          <div className="vdl-subtitle">Video Downloader API — Test Console</div>
          <div className="vdl-base-url">
            <label>BASE URL</label>
            <input 
              type="text" 
              value={baseUrl}
              onChange={(e) => setBaseUrl(e.target.value)}
              className="vdl-input"
            />
          </div>
        </header>

        {/* Tabs */}
        <Tabs value={activeTab} onValueChange={setActiveTab}>
          <TabsList className="vdl-tabs bg-transparent border-0 p-0 h-auto">
            <TabsTrigger value="download" className="vdl-tab data-[state=active]:vdl-text-accent">
              <Play className="h-3 w-3" /> Download
            </TabsTrigger>
            <TabsTrigger value="list" className="vdl-tab data-[state=active]:vdl-text-accent">
              <List className="h-3 w-3" /> My Videos
            </TabsTrigger>
            <TabsTrigger value="get" className="vdl-tab data-[state=active]:vdl-text-accent">
              <Eye className="h-3 w-3" /> Lookup
            </TabsTrigger>
          </TabsList>

          {/* ── Download Tab (Unified Flow) ───────────────────────────── */}
          <TabsContent value="download">
            <div className="vdl-card">
              <div className="vdl-card-title">
                <span className="vdl-method-badge vdl-method-post">POST</span>
                Download Video
                <span className="vdl-endpoint">/api/v1/videos/download</span>
              </div>

              {/* Input Form */}
              <div className="vdl-field">
                <label>Video URL <span>*</span></label>
                <input 
                  type="url" 
                  placeholder="https://www.youtube.com/watch?v=..."
                  value={downloadUrl}
                  onChange={(e) => setDownloadUrl(e.target.value)}
                  className="vdl-input"
                  disabled={isFetchingInfo || isDownloading}
                />
              </div>

              <div className="vdl-row">
                <div className="vdl-field">
                  <label>Quality</label>
                  <select 
                    value={downloadQuality}
                    onChange={(e) => setDownloadQuality(e.target.value)}
                    disabled={audioOnly || isFetchingInfo || isDownloading}
                    className="vdl-select"
                  >
                    <option value="best">Best (auto)</option>
                    <option value="1080">1080p</option>
                    <option value="720">720p</option>
                    <option value="480">480p</option>
                    <option value="360">360p</option>
                  </select>
                </div>
                <div className="vdl-field">
                  <label>Format</label>
                  <select 
                    value={downloadFormat}
                    onChange={(e) => setDownloadFormat(e.target.value)}
                    disabled={audioOnly || isFetchingInfo || isDownloading}
                    className="vdl-select"
                  >
                    <option value="mp4">MP4</option>
                    <option value="webm">WebM</option>
                    <option value="mp3">MP3</option>
                  </select>
                </div>
              </div>

              <div className="vdl-toggle-row">
                <label className="vdl-switch">
                  <input 
                    type="checkbox" 
                    checked={audioOnly} 
                    onChange={(e) => setAudioOnly(e.target.checked)}
                    disabled={isFetchingInfo || isDownloading}
                  />
                  <span className="vdl-slider"></span>
                </label>
                <label className="vdl-cursor-pointer">Audio Only (MP3)</label>
              </div>

              {/* Main Action Button */}
              <button 
                className="vdl-btn vdl-btn-primary" 
                onClick={handleDownload} 
                disabled={isFetchingInfo || isDownloading || !downloadUrl.trim()}
              >
                {isFetchingInfo && <><Loader2 className="h-4 w-4 animate-spin" /> Fetching Info...</>}
                {isDownloading && !isFetchingInfo && <><Loader2 className="h-4 w-4 animate-spin" /> Downloading...</>}
                {!isFetchingInfo && !isDownloading && '▶ Start Download'}
              </button>

              {/* Error Display */}
              {downloadError && (
                <div className="vdl-response-wrap">
                  <div className="vdl-text-danger vdl-text-xs flex items-center gap-2">
                    <AlertCircle className="h-4 w-4" />
                    {downloadError}
                  </div>
                </div>
              )}

              {/* ✅ Info Card + Progress + Download Button (All-in-One) */}
              {videoInfo && (
                <div className="vdl-mt-6">
                  <InfoCard info={videoInfo} showActions={true} />
                </div>
              )}
            </div>

            {/* Quick Examples */}
            <div className="vdl-card">
              <div className="vdl-card-title">Quick Examples</div>
              <div className="vdl-flex vdl-flex-wrap vdl-gap-2">
                {[
                  { url: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', q: '720', f: 'mp4', label: 'YouTube 720p' },
                  { url: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', q: 'best', f: 'mp4', label: 'YouTube Best' },
                  { url: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ', q: 'best', f: 'mp3', a: true, label: '🎵 Audio Only' },
                ].map((ex, i) => (
                  <button 
                    key={i}
                    className="vdl-btn vdl-btn-ghost vdl-btn-sm"
                    onClick={() => {
                      setDownloadUrl(ex.url);
                      setDownloadQuality(ex.q);
                      setDownloadFormat(ex.f);
                      setAudioOnly(!!ex.a);
                    }}
                    disabled={isFetchingInfo || isDownloading}
                  >
                    {ex.label}
                  </button>
                ))}
              </div>
            </div>
          </TabsContent>

          {/* ── List Tab ─────────────────────────────────────────────── */}
          <TabsContent value="list">
            <div className="vdl-card">
              <div className="vdl-card-title">
                <span className="vdl-method-badge vdl-method-get">GET</span>
                My Downloads
                <span className="vdl-endpoint">/api/v1/videos</span>
              </div>

              <div className="vdl-flex vdl-gap-4 vdl-items-end vdl-mb-4">
                <div className="vdl-field vdl-flex-1">
                  <label>Filter by Status</label>
                  <select 
                    value={listStatusFilter}
                    onChange={(e) => setListStatusFilter(e.target.value)}
                    className="vdl-select"
                  >
                    <option value="">All</option>
                    <option value="pending">Pending</option>
                    <option value="downloading">Downloading</option>
                    <option value="completed">Completed</option>
                    <option value="failed">Failed</option>
                  </select>
                </div>
                <button 
                  className="vdl-btn vdl-btn-primary" 
                  onClick={listVideos} 
                  disabled={listLoading}
                >
                  {listLoading ? <Loader2 className="h-4 w-4 animate-spin" /> : <RefreshCw className="h-4 w-4" />}
                  Refresh
                </button>
              </div>

              <div className="vdl-video-list">
                {listLoading ? (
                  <div className="vdl-text-muted vdl-text-xs py-8 text-center flex items-center justify-center gap-2">
                    <Loader2 className="h-4 w-4 animate-spin" /> Loading...
                  </div>
                ) : listData.length === 0 ? (
                  <div className="vdl-text-muted vdl-text-xs py-8 text-center">
                    No downloads yet. Start one above! 🎬
                  </div>
                ) : (
                  <>
                    <div className="vdl-text-xs vdl-text-muted vdl-mb-2">{listCount} videos</div>
                    {listData.map(renderVideoItem)}
                  </>
                )}
              </div>
            </div>
          </TabsContent>

          {/* ── Lookup Tab (Manual ID Check) ─────────────────────────── */}
          <TabsContent value="get">
            <div className="vdl-card">
              <div className="vdl-card-title">
                <span className="vdl-method-badge vdl-method-get">GET</span>
                Lookup by ID
                <span className="vdl-endpoint">/api/v1/videos/:id</span>
              </div>

              <div className="vdl-flex vdl-gap-4 vdl-items-end">
                <div className="vdl-field vdl-flex-1">
                  <label>Video ID</label>
                  <input 
                    placeholder="uuid from a previous download"
                    value={getVideoId}
                    onChange={(e) => setGetVideoId(e.target.value)}
                    className="vdl-input vdl-font-mono"
                  />
                </div>
                <div className="vdl-flex vdl-gap-2">
                  <button className="vdl-btn vdl-btn-primary" onClick={getVideo}>
                    Lookup
                  </button>
                  <button className="vdl-btn vdl-btn-ghost" onClick={toggleManualPolling}>
                    {isManualPolling ? <Square className="h-3 w-3" /> : <RefreshCw className="h-3 w-3" />}
                    {isManualPolling ? 'Stop' : 'Auto'}
                  </button>
                </div>
              </div>

              {isManualPolling && (
                <div className="vdl-flex vdl-items-center vdl-gap-2 vdl-text-xs vdl-text-muted vdl-mt-3">
                  <span className="vdl-polling-dot" />
                  Auto-refreshing every 3s…
                </div>
              )}

              {/* Reuse the InfoCard for manual lookup too */}
              {getResponse?.data && <div className="vdl-mt-6"><InfoCard info={getResponse.data} showActions={false} /></div>}
              
              {/* Show download button for completed manual lookups */}
              {getResponse?.data?.status === 'completed' && (
                <button 
                  className="vdl-btn vdl-btn-primary vdl-mt-4 w-full"
                  onClick={() => window.open(getFileUrl(getResponse.data!.id), '_blank')}
                >
                  <Download className="h-4 w-4" /> Download File
                </button>
              )}
            </div>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}