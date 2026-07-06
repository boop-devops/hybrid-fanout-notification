# POC-003: Push-on-Write vs Pull-on-Read

## Mục Tiêu

Từ **push thuần** (POC-002) sang **hybrid**: hệ thống tự quyết định — theo ngưỡng follower count — post nào fan-out ngay lúc ghi (**push-on-write**, real-time), post nào chỉ lưu lại chờ follower tự hỏi (**pull-on-read**, chịu tải).

POC này trả lời: *"Khi nào nên Push, khi nào nên Pull — và làm sao để celebrity không đánh sập hệ thống mỗi lần đăng bài?"*

> Nguyên tắc trung tâm (PROBLEM.md): **hệ thống không scale theo số follower, mà scale theo usage pattern.**

## Phạm Vi

### Bao gồm

✓ RoutePolicy (Domain Service): `followerCount ≥ FANOUT_THRESHOLD` → pull, ngược lại → push  
✓ Đường push kế thừa nguyên vẹn POC-002 (direct/queued, Connection Index, selective)  
✓ Post Store: sequence toàn cục + ring buffer per author (`POST_STORE_CAP`)  
✓ `GET /notifications?userId=&afterSeq=&limit=` — materialize-on-read, cursor client giữ  
✓ Đường pull **không đọc follower list** — O(1) lúc ghi bất kể N  
✓ `/stats` mở rộng + benchmark push vs pull ở 10 / 1.000 / 100.000 followers  

### KHÔNG bao gồm

✗ Persistence bền vững, replay per-recipient, ACK (Post Store in-memory) — POC-005  
✗ Push "hint"/digest báo client pull — ghi nhận cho POC-007 (Decision 18)  
✗ Connection Registry đa node, Presence — POC-004  
✗ Backpressure policy (kể cả bão pull) — POC-006  
✗ Authentication, feed ranking, ngưỡng động  

## Kiến Trúc

```
POST /posts ──► PostService ──► SocialGraph.FollowerCount(author)   [O(1) — chỉ đếm]
                     │
                     ▼
               RoutePolicy (domain: ngưỡng nghiệp vụ)
                ┌────┴────┐
              push       pull
                │          │
                ▼          ▼
  Followers(author)   PostStore.Append(post)        [O(1) — không notification]
  FanoutExecutor           │ seq++
  (direct|queued)          │
        │                  ▼
        ▼             GET /notifications?userId=&afterSeq=   ◄── follower mở app
  WS → follower            │
  online (real-time)       ▼
                      Followees(user) → ListAfter → BuildNotification (lúc đọc)
```

Hai đường dùng **chung** `BuildNotification` — notification pull giống hệt push (một quy tắc, hai thời điểm thực thi).

## Cách Chạy

```bash
docker compose up --build                        # threshold mặc định: 1000
FANOUT_THRESHOLD=3 docker compose up --build     # hạ ngưỡng để demo nhanh route pull
FANOUT_STRATEGY=direct docker compose up --build # đổi executor đường push
```

Demo nhanh (mở <http://localhost:8080> ở 2 tab với userId `b`, `c`, hoặc curl):

```bash
# author thường: alice ← b, c  → route push (real-time)
curl -X POST http://localhost:8080/admin/seed \
  -H 'Content-Type: application/json' \
  -d '{"authorId":"alice","followerIds":["b","c"]}'
curl -X POST http://localhost:8080/posts \
  -H 'Content-Type: application/json' \
  -d '{"authorId":"alice","content":"Xin chào"}'          # → route: "push"

# celebrity: 100k follower giả + b, c  → route pull (WS im lặng)
curl -X POST http://localhost:8080/admin/seed \
  -H 'Content-Type: application/json' \
  -d '{"authorId":"celeb-01","followers":100000,"followerIds":["b","c"]}'
curl -X POST http://localhost:8080/posts \
  -H 'Content-Type: application/json' \
  -d '{"authorId":"celeb-01","content":"Hôm nay trời đẹp"}' # → route: "pull"

# b tự kéo — notification tính tại thời điểm đọc
curl 'http://localhost:8080/notifications?userId=b&afterSeq=0'
# → items[0].seq làm cursor cho lần sau:
curl 'http://localhost:8080/notifications?userId=b&afterSeq=1'   # → rỗng (không trùng)

curl http://localhost:8080/stats   # delivered (push) vs pullDelivered (pull)
```

Kiểm thử:

```bash
go test ./...            # unit + integration (kịch bản hybrid, CẢ 2 strategy push)
./scripts/e2e.sh         # E2E trên server Docker
./scripts/benchmark.sh   # bảng push vs pull → điền 10-poc-validation mục 4
```

## Cấu Hình

| Biến | Mặc định | Ý nghĩa |
|------|----------|---------|
| FANOUT_THRESHOLD | 1000 | Follower count từ đây trở lên → route pull |
| POST_STORE_CAP | 100 | Số post giữ lại per author (retention) |
| PULL_LIMIT_DEFAULT / PULL_LIMIT_MAX | 50 / 200 | Giới hạn `limit` của pull |
| FANOUT_STRATEGY, WORKER_COUNT, QUEUE_SIZE, BATCH_SIZE | queued, 4, 1024, 500 | Đường push (kế thừa POC-002) |

## Tài Liệu

| File | Mô Tả |
|------|-------|
| [01-discovery.md](./docs/01-discovery.md) | Vì sao hybrid; chi phí ghi vs chi phí đọc |
| [02-requirements.md](./docs/02-requirements.md) | FR/NFR, out of scope |
| [03-use-cases.md](./docs/03-use-cases.md) | 8 use case (route, lưu post, pull...) |
| [04-domain-model.md](./docs/04-domain-model.md) | RoutePolicy, StoredPost/Seq, một quy tắc hai thời điểm |
| [05-sequence-diagrams.md](./docs/05-sequence-diagrams.md) | Route push, route pull, pull-on-read, timeline |
| [06-architecture.md](./docs/06-architecture.md) | Decision 14–18, cấu hình |
| [07-api-design.md](./docs/07-api-design.md) | GET /notifications, cursor, /stats mở rộng |
| [08-data-model.md](./docs/08-data-model.md) | Post Store, graph 2 chiều, ước lượng memory |
| [09-implementation-plan.md](./docs/09-implementation-plan.md) | 8 phase, copy từ POC-002 |
| [10-poc-validation.md](./docs/10-poc-validation.md) | 18 TC + bảng benchmark push vs pull |
| [11-retrospective.md](./docs/11-retrospective.md) | Template — điền sau nghiệm thu |

## Key Concepts

- **Push-on-Write**: chi phí lúc ghi, O(N follower), real-time — cho author thường.
- **Pull-on-Read**: chi phí lúc đọc, O(số lần đọc thật) — cho celebrity; O(1) lúc đăng.
- **RoutePolicy vs FanoutPolicy**: "đi đường nào" (mọi post) tách khỏi "ai nhận gì" (chỉ push) — cả hai là Domain Service.
- **Materialize-on-Read**: notification pull dựng lúc đọc bằng CÙNG quy tắc với push (`BuildNotification`).
- **Sequence + Cursor**: client giữ `afterSeq`, server stateless — mầm của Replay (POC-005).
- **Retention**: ring buffer per author — pull không phải replay; giới hạn công khai.

## Kế Tiếp

**POC-004**: đường push của POC-003 vẫn là MỘT node. Khi cần nhiều WebSocket Server: ai nhớ user đang kết nối ở đâu? → Connection Registry, Presence, Routing.

---

**Trạng Thái**: Đã implement — chờ nghiệm thu trên máy dev (`go test ./...`, `docker compose up`, e2e + benchmark → điền số vào 10-poc-validation)  
**Ngày Tạo**: 2026-07-06
