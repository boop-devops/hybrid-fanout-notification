package application

import (
	"context"
	"log/slog"

	"github.com/dxai-solutions/hybrid-fanout-notification/poc003/internal/domain"
)

// Deliverer là port MỘT CHIỀU (fire-and-forget, at-most-once) sang tầng
// Infrastructure — tiến hóa của port Broadcaster POC-001 (04-domain-model, mục 6).
// Hiện thực: WebSocket Hub tra Connection Index theo n.RecipientID;
// recipient Offline → drop (đếm, không lỗi).
type Deliverer interface {
	Deliver(n domain.Notification)
}

// FanoutExecutor là CƠ CHẾ thực thi fan-out — tách khỏi FanoutPolicy
// (nghiệp vụ) theo Decision 9. Đổi executor không đổi nghiệp vụ.
type FanoutExecutor interface {
	// Execute nhận Post + danh sách follower đã chốt (snapshot).
	Execute(post domain.Post, followers []string)
	// QueueDepth phục vụ /stats (0 với DirectExecutor).
	QueueDepth() int
}

// ---------------------------------------------------------------------------
// DirectExecutor — fan-out đồng bộ ngay trong request (05-sequence, Seq 2).
// API latency tỉ lệ theo N — chính là điều TC benchmark phải đo được.
// ---------------------------------------------------------------------------

type DirectExecutor struct {
	policy    domain.FanoutPolicy
	deliverer Deliverer
	logger    *slog.Logger
}

func NewDirectExecutor(d Deliverer, logger *slog.Logger) *DirectExecutor {
	return &DirectExecutor{deliverer: d, logger: logger}
}

func (e *DirectExecutor) Execute(post domain.Post, followers []string) {
	notifications, err := e.policy.Fanout(post, followers)
	if err != nil {
		e.logger.Error("direct fanout failed", "postId", post.ID, "error", err)
		return
	}
	for _, n := range notifications {
		e.deliverer.Deliver(n)
	}
}

func (e *DirectExecutor) QueueDepth() int { return 0 }

// ---------------------------------------------------------------------------
// QueuedExecutor — bounded queue + worker pool + batch (05-sequence, Seq 3).
// POST /posts trả về ngay; worker giao dần ở nền.
// ---------------------------------------------------------------------------

// FanoutJob là đơn vị công việc fan-out — runtime object, KHÔNG phải
// domain entity (08-data-model, mục 2.3). Mất khi restart (at-most-once).
type FanoutJob struct {
	Post      domain.Post
	Followers []string
}

type QueuedExecutor struct {
	policy    domain.FanoutPolicy
	deliverer Deliverer
	queue     chan FanoutJob
	workers   int
	batchSize int
	stats     *Stats
	logger    *slog.Logger
}

func NewQueuedExecutor(d Deliverer, stats *Stats, workers, queueSize, batchSize int, logger *slog.Logger) *QueuedExecutor {
	return &QueuedExecutor{
		deliverer: d,
		queue:     make(chan FanoutJob, queueSize),
		workers:   workers,
		batchSize: batchSize,
		stats:     stats,
		logger:    logger,
	}
}

// Start khởi động worker pool. Worker dừng theo context (graceful shutdown);
// job còn trong queue bị bỏ — chấp nhận với at-most-once (POC-005 mới có
// persistence để làm hơn thế).
func (e *QueuedExecutor) Start(ctx context.Context) {
	for i := 0; i < e.workers; i++ {
		go e.workerLoop(ctx, i)
	}
}

// Execute enqueue job. Queue đầy → BLOCK producer — hành vi được ghi nhận
// có chủ đích (Decision 10); chính sách thật thuộc POC-006.
func (e *QueuedExecutor) Execute(post domain.Post, followers []string) {
	e.queue <- FanoutJob{Post: post, Followers: followers}
}

func (e *QueuedExecutor) QueueDepth() int { return len(e.queue) }

func (e *QueuedExecutor) workerLoop(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-e.queue:
			e.process(job)
		}
	}
}

// process chia follower thành batch (Decision 13: job lớn không chiếm worker
// quá lâu, giữ fairness giữa các post) rồi Policy → Deliver từng notification.
func (e *QueuedExecutor) process(job FanoutJob) {
	followers := job.Followers
	for start := 0; start < len(followers); start += e.batchSize {
		end := min(start+e.batchSize, len(followers))

		notifications, err := e.policy.Fanout(job.Post, followers[start:end])
		if err != nil {
			e.logger.Error("queued fanout batch failed", "postId", job.Post.ID, "error", err)
			continue
		}
		for _, n := range notifications {
			e.deliverer.Deliver(n)
		}
	}
	e.stats.JobsDone.Add(1)
}
