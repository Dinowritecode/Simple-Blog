package main

// ============================================================
// albums.go —— 相册与照片组（Batch）功能
//
// 数据模型：
//   · album          相册（标题 / 简介 / 封面 / 点赞 / 评论）
//   · album_batches  一组上传的照片（组描述类似说说、拍摄时间、整组点赞与评论）
//   · album_photos   照片组里的单张照片（每张可单独命名 caption/name，支持单张点赞）
//
// 权限设计：
//   · 浏览、点赞（相册 / 照片组 / 单张照片）：公开（blog_visitor Cookie 去重）
//   · 评论 / 回复（相册 / 照片组）：需登录（复用文章与说说的两级评论结构）
//   · 创建/编辑/删除相册、上传/删除照片组或单张照片：仅站长（adminMiddleware）
// ============================================================

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const (
	albumTitleMax   = 80
	albumDescMax    = 600
	batchDescMax    = 1000
	photoNameMax    = 120
	pinnedPreviewN  = 4
)

// Album 相册概览 / 详情模型
type Album struct {
	ID            int64        `json:"id"`
	Title         string       `json:"title"`
	Description   string       `json:"description"`
	Cover         string       `json:"cover"`
	Pinned        bool         `json:"pinned"`
	Likes         int          `json:"likes"`
	Liked         bool         `json:"liked"`
	PhotoCount    int          `json:"photoCount"`
	Comments      int          `json:"comments"`
	CreatedAt     time.Time    `json:"createdAt"`
	UpdatedAt     time.Time    `json:"updatedAt"`
	PreviewPhotos []AlbumPhoto `json:"previewPhotos,omitempty"`
}

// AlbumPhoto 相册里的单张照片（name 为单张图片命名）
type AlbumPhoto struct {
	ID        int64     `json:"id"`
	AlbumID   int64     `json:"albumId"`
	BatchID   int64     `json:"batchId"`
	URL       string    `json:"url"`
	Name      string    `json:"name"`
	Caption   string    `json:"caption"`
	TakenAt   time.Time `json:"takenAt"`
	Likes     int       `json:"likes"`
	Liked     bool      `json:"liked"`
	CreatedAt time.Time `json:"createdAt"`
}

// AlbumBatch 一组上传的照片（按组显示描述、点赞、浏览量与评论）
type AlbumBatch struct {
	ID          int64        `json:"id"`
	AlbumID     int64        `json:"albumId"`
	AlbumTitle  string       `json:"albumTitle"`
	Description string       `json:"description"`
	TakenAt     time.Time    `json:"takenAt"`
	Likes       int          `json:"likes"`
	Liked       bool         `json:"liked"`
	Views       int          `json:"views"`
	Comments    int          `json:"comments"`
	CreatedAt   time.Time    `json:"createdAt"`
	Photos      []AlbumPhoto `json:"photos"`
}

const albumSelect = `SELECT a.id, a.title, a.description,
	COALESCE(NULLIF(a.cover, ''), (SELECT p.url FROM album_photos p WHERE p.album_id = a.id ORDER BY p.taken_at DESC, p.id DESC LIMIT 1), '') AS cover,
	a.pinned, a.likes,
	EXISTS(SELECT 1 FROM album_likes al WHERE al.album_id = a.id AND al.visitor = ?) AS liked,
	(SELECT COUNT(*) FROM album_photos p WHERE p.album_id = a.id) AS photo_count,
	(SELECT COUNT(*) FROM album_comments ac WHERE ac.album_id = a.id) AS comments,
	a.created_at, a.updated_at
	FROM albums a`

func scanAlbum(row interface{ Scan(...any) error }) (Album, error) {
	var a Album
	err := row.Scan(
		&a.ID, &a.Title, &a.Description, &a.Cover, &a.Pinned,
		&a.Likes, &a.Liked, &a.PhotoCount, &a.Comments,
		&a.CreatedAt, &a.UpdatedAt,
	)
	return a, err
}

// ensureLegacyPhotoBatches 把旧版本里 batch_id = 0 的历史照片自动归入对应的 album_batches，
// 保证升级后已有照片在时间轴、分组与评论中无缝生效。
func ensureLegacyPhotoBatches() {
	var orphanCount int
	if err := q.QueryRow(`SELECT COUNT(*) FROM album_photos WHERE batch_id = 0`).Scan(&orphanCount); err != nil || orphanCount == 0 {
		return
	}
	rows, err := q.Query(`SELECT id, album_id, caption, taken_at, likes, created_at FROM album_photos WHERE batch_id = 0 ORDER BY taken_at ASC, id ASC`)
	if err != nil {
		return
	}
	type orphan struct {
		id, albumID int64
		caption     string
		takenAt     time.Time
		likes       int
		createdAt   time.Time
	}
	var list []orphan
	for rows.Next() {
		var o orphan
		if rows.Scan(&o.id, &o.albumID, &o.caption, &o.takenAt, &o.likes, &o.createdAt) == nil {
			list = append(list, o)
		}
	}
	rows.Close()

	// 同一批次上传的历史照片具有相同的 album_id 与 created_at，归入同一个 album_batches 记录
	type batchKey struct {
		albumID   int64
		createdAt int64
	}
	batchByKey := map[batchKey]int64{}
	for _, o := range list {
		key := batchKey{albumID: o.albumID, createdAt: o.createdAt.UnixMicro()}
		bid, ok := batchByKey[key]
		if !ok {
			var err error
			bid, err = insertReturningID(
				`INSERT INTO album_batches (album_id, description, taken_at, likes, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id`,
				o.albumID, o.caption, o.takenAt, o.likes, o.createdAt,
			)
			if err != nil || bid <= 0 {
				continue
			}
			batchByKey[key] = bid
		}
		_, _ = q.Exec(`UPDATE album_photos SET batch_id = ?, caption = '' WHERE id = ?`, bid, o.id)
	}
}

func queryAlbumPhotos(albumID int64, visitor string, limit int) ([]AlbumPhoto, error) {
	sqlStr := `SELECT p.id, p.album_id, p.batch_id, p.url, p.caption, p.taken_at, p.likes,
		EXISTS(SELECT 1 FROM album_photo_likes pl WHERE pl.photo_id = p.id AND pl.visitor = ?) AS liked,
		p.created_at
		FROM album_photos p
		WHERE p.album_id = ?
		ORDER BY p.taken_at DESC, p.id DESC`
	var rows *sql.Rows
	var err error
	if limit > 0 {
		rows, err = q.Query(sqlStr+` LIMIT ?`, visitor, albumID, limit)
	} else {
		rows, err = q.Query(sqlStr, visitor, albumID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]AlbumPhoto, 0)
	for rows.Next() {
		var p AlbumPhoto
		if err := rows.Scan(&p.ID, &p.AlbumID, &p.BatchID, &p.URL, &p.Name, &p.TakenAt, &p.Likes, &p.Liked, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.Caption = p.Name
		list = append(list, p)
	}
	return list, rows.Err()
}

func attachBatchPhotos(batches []AlbumBatch, visitor string) error {
	if len(batches) == 0 {
		return nil
	}
	idxByID := make(map[int64]int, len(batches))
	placeholders := make([]string, len(batches))
	args := make([]any, 0, len(batches)+1)
	args = append(args, visitor)
	for i := range batches {
		batches[i].Photos = []AlbumPhoto{}
		idxByID[batches[i].ID] = i
		placeholders[i] = "?"
		args = append(args, batches[i].ID)
	}

	rows, err := q.Query(
		`SELECT p.id, p.album_id, p.batch_id, p.url, p.caption, p.taken_at, p.likes,
		        EXISTS(SELECT 1 FROM album_photo_likes pl WHERE pl.photo_id = p.id AND pl.visitor = ?) AS liked,
		        p.created_at
		 FROM album_photos p
		 WHERE p.batch_id IN (`+strings.Join(placeholders, ",")+`)
		 ORDER BY p.id ASC`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var p AlbumPhoto
		if err := rows.Scan(&p.ID, &p.AlbumID, &p.BatchID, &p.URL, &p.Name, &p.TakenAt, &p.Likes, &p.Liked, &p.CreatedAt); err != nil {
			return err
		}
		p.Caption = p.Name
		if idx, ok := idxByID[p.BatchID]; ok {
			batches[idx].Photos = append(batches[idx].Photos, p)
		}
	}
	return rows.Err()
}

// loadAlbumActivity 统计某相册最近 371 天每天的照片数（按 taken_at 统计），
// 供前端渲染 GitHub 风格的相册活跃度热力图。
func loadAlbumActivity(albumID int64) []ActivityDay {
	counts := map[string]int{}
	rows, err := q.Query(
		`SELECT to_char(taken_at, 'YYYY-MM-DD'), COUNT(*)
		 FROM album_photos
		 WHERE album_id = ? AND taken_at >= CURRENT_DATE - INTERVAL '370 days'
		 GROUP BY 1`, albumID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var day string
			var n int
			if rows.Scan(&day, &n) == nil {
				counts[day] += n
			}
		}
	}

	out := make([]ActivityDay, 0, activityDays)
	today := time.Now()
	for i := activityDays - 1; i >= 0; i-- {
		d := today.AddDate(0, 0, -i).Format("2006-01-02")
		out = append(out, ActivityDay{Date: d, Count: counts[d]})
	}
	return out
}

func isSafeImageURL(u string) bool {
	u = strings.TrimSpace(u)
	return strings.HasPrefix(u, "/uploads/") || strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
}

func parseTakenAt(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Now()
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t
		}
	}
	return time.Now()
}

// ---------- 跨相册日期主轴（按照片组分批返回，支持日历索引与双向窗口跳转） ----------

// AlbumCalendarDay 日历索引的一天：该日发布了多少照片 / 多少组
type AlbumCalendarDay struct {
	Date    string `json:"date"`    // YYYY-MM-DD
	Batches int    `json:"batches"` // 当日照片组数
	Photos  int    `json:"photos"`  // 当日照片总数
}

// handleGetAlbumCalendar GET /api/albums/calendar
// 返回所有有照片发布的日期及其照片/组数，供时间轴日历索引渲染蓝色透明度高亮。
func handleGetAlbumCalendar(c *gin.Context) {
	ensureLegacyPhotoBatches()

	rows, err := q.Query(
		`SELECT to_char(b.taken_at, 'YYYY-MM-DD') AS day,
		        COUNT(DISTINCT b.id) AS batches,
		        COUNT(p.id) AS photos
		 FROM album_batches b
		 JOIN albums a ON a.id = b.album_id
		 JOIN album_photos p ON p.batch_id = b.id
		 GROUP BY 1
		 ORDER BY 1 ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询相册日历索引失败"})
		return
	}
	defer rows.Close()

	days := make([]AlbumCalendarDay, 0)
	maxPhotos := 0
	for rows.Next() {
		var d AlbumCalendarDay
		if err := rows.Scan(&d.Date, &d.Batches, &d.Photos); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取日历索引失败"})
			return
		}
		if d.Photos > maxPhotos {
			maxPhotos = d.Photos
		}
		days = append(days, d)
	}
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取日历索引失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"days":      days,
		"maxPhotos": maxPhotos,
	})
}

// handleListAlbumTimeline GET /api/albums/timeline?limit=6&offset=0&date=YYYY-MM-DD
// 当传入 date（YYYY-MM-DD）时，自动定位到该日期的起始偏移，仅返回该节点附近的局部窗口，
// 并返回 startOffset / endOffset / hasNewer / hasOlder 供前端按需上下加载临近时间段内容。
func handleListAlbumTimeline(c *gin.Context) {
	ensureLegacyPhotoBatches()

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "6"))
	if limit <= 0 {
		limit = 6
	}
	if limit > 30 {
		limit = 30
	}
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if offset < 0 {
		offset = 0
	}

	v := visitorID(c)
	var total int
	_ = q.QueryRow(
		`SELECT COUNT(*) FROM album_batches b
		 JOIN albums a ON a.id = b.album_id
		 WHERE EXISTS(SELECT 1 FROM album_photos p WHERE p.batch_id = b.id)`).Scan(&total)

	anchorDate := strings.TrimSpace(c.Query("date"))
	if anchorDate != "" {
		if _, err := time.Parse("2006-01-02", anchorDate); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "日期格式应为 YYYY-MM-DD"})
			return
		}
		var newerCount, onDateCount int
		_ = q.QueryRow(
			`SELECT COUNT(*) FROM album_batches b
			 JOIN albums a ON a.id = b.album_id
			 WHERE EXISTS(SELECT 1 FROM album_photos p WHERE p.batch_id = b.id)
			   AND to_char(b.taken_at, 'YYYY-MM-DD') > ?`, anchorDate).Scan(&newerCount)
		_ = q.QueryRow(
			`SELECT COUNT(*) FROM album_batches b
			 JOIN albums a ON a.id = b.album_id
			 WHERE EXISTS(SELECT 1 FROM album_photos p WHERE p.batch_id = b.id)
			   AND to_char(b.taken_at, 'YYYY-MM-DD') = ?`, anchorDate).Scan(&onDateCount)
		offset = newerCount
		if onDateCount > limit {
			if onDateCount > 12 {
				limit = 12
			} else {
				limit = onDateCount
			}
		}
		if offset >= total && total > 0 {
			offset = total - 1
		}
	}

	rows, err := q.Query(
		`SELECT b.id, b.album_id, a.title, b.description, b.taken_at, b.likes,
		        EXISTS(SELECT 1 FROM album_batch_likes bl WHERE bl.batch_id = b.id AND bl.visitor = ?) AS liked,
		        b.views,
		        (SELECT COUNT(*) FROM album_batch_comments bc WHERE bc.batch_id = b.id) AS comments,
		        b.created_at
		 FROM album_batches b
		 JOIN albums a ON a.id = b.album_id
		 WHERE EXISTS(SELECT 1 FROM album_photos p WHERE p.batch_id = b.id)
		 ORDER BY b.taken_at DESC, b.id DESC
		 LIMIT ? OFFSET ?`, v, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询相册时间轴失败"})
		return
	}
	defer rows.Close()

	batches := make([]AlbumBatch, 0, limit)
	for rows.Next() {
		var b AlbumBatch
		if err := rows.Scan(&b.ID, &b.AlbumID, &b.AlbumTitle, &b.Description, &b.TakenAt, &b.Likes, &b.Liked, &b.Views, &b.Comments, &b.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取照片组失败"})
			return
		}
		batches = append(batches, b)
	}
	if err := attachBatchPhotos(batches, v); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "加载照片失败"})
		return
	}

	endOffset := offset + len(batches)
	c.JSON(http.StatusOK, gin.H{
		"items":       batches,
		"total":       total,
		"startOffset": offset,
		"endOffset":   endOffset,
		"hasNewer":    offset > 0,
		"hasOlder":    endOffset < total,
		"hasMore":     endOffset < total,
		"anchorDate":  anchorDate,
	})
}

// ---------- 公开接口：相册列表 / 详情 / 点赞 ----------

// handleListAlbums GET /api/albums
func handleListAlbums(c *gin.Context) {
	v := visitorID(c)
	rows, err := q.Query(albumSelect+` ORDER BY a.pinned DESC, a.updated_at DESC, a.id DESC`, v)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询相册失败"})
		return
	}
	defer rows.Close()

	var pinned *Album
	others := make([]Album, 0)
	for rows.Next() {
		a, err := scanAlbum(rows)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取相册失败"})
			return
		}
		if a.Pinned && pinned == nil {
			copyA := a
			pinned = &copyA
		} else {
			others = append(others, a)
		}
	}

	if pinned != nil {
		preview, err := queryAlbumPhotos(pinned.ID, v, pinnedPreviewN)
		if err == nil {
			pinned.PreviewPhotos = preview
		} else {
			pinned.PreviewPhotos = []AlbumPhoto{}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"pinned": pinned,
		"items":  others,
	})
}

// handleGetAlbum GET /api/albums/:id
func handleGetAlbum(c *gin.Context) {
	ensureLegacyPhotoBatches()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的相册 ID"})
		return
	}
	v := visitorID(c)

	a, err := scanAlbum(q.QueryRow(albumSelect+` WHERE a.id = ?`, v, id))
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	rows, err := q.Query(
		`SELECT b.id, b.album_id, ?, b.description, b.taken_at, b.likes,
		        EXISTS(SELECT 1 FROM album_batch_likes bl WHERE bl.batch_id = b.id AND bl.visitor = ?) AS liked,
		        b.views,
		        (SELECT COUNT(*) FROM album_batch_comments bc WHERE bc.batch_id = b.id) AS comments,
		        b.created_at
		 FROM album_batches b
		 WHERE b.album_id = ? AND EXISTS(SELECT 1 FROM album_photos p WHERE p.batch_id = b.id)
		 ORDER BY b.taken_at DESC, b.id DESC`, a.Title, v, a.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "加载照片组失败"})
		return
	}
	defer rows.Close()

	batches := make([]AlbumBatch, 0)
	for rows.Next() {
		var b AlbumBatch
		if err := rows.Scan(&b.ID, &b.AlbumID, &b.AlbumTitle, &b.Description, &b.TakenAt, &b.Likes, &b.Liked, &b.Views, &b.Comments, &b.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取照片组失败"})
			return
		}
		batches = append(batches, b)
	}
	if err := attachBatchPhotos(batches, v); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "加载照片失败"})
		return
	}

	// 汇总扁平照片列表，便于灯箱全局左右切换
	flatPhotos := make([]AlbumPhoto, 0)
	for _, b := range batches {
		flatPhotos = append(flatPhotos, b.Photos...)
	}

	c.JSON(http.StatusOK, gin.H{
		"album":    a,
		"batches":  batches,
		"photos":   flatPhotos,
		"activity": loadAlbumActivity(a.ID),
	})
}

// handleLikeAlbum POST /api/albums/:id/like
func handleLikeAlbum(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的相册 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM albums WHERE id = ?`, id).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
		return
	}

	v := visitorID(c)
	var already int
	_ = q.QueryRow(`SELECT COUNT(*) FROM album_likes WHERE album_id = ? AND visitor = ?`, id, v).Scan(&already)

	liked := false
	if already > 0 {
		_, _ = q.Exec(`DELETE FROM album_likes WHERE album_id = ? AND visitor = ?`, id, v)
		_, _ = q.Exec(`UPDATE albums SET likes = GREATEST(likes - 1, 0) WHERE id = ?`, id)
	} else {
		if _, err := q.Exec(`INSERT INTO album_likes (album_id, visitor) VALUES (?, ?) ON CONFLICT DO NOTHING`, id, v); err == nil {
			_, _ = q.Exec(`UPDATE albums SET likes = likes + 1 WHERE id = ?`, id)
			liked = true
		}
	}

	var likes int
	_ = q.QueryRow(`SELECT likes FROM albums WHERE id = ?`, id).Scan(&likes)
	c.JSON(http.StatusOK, gin.H{"liked": liked, "likes": likes})
}

// handleLikeAlbumBatch POST /api/albums/batches/:batchId/like
func handleLikeAlbumBatch(c *gin.Context) {
	bid, err := strconv.ParseInt(c.Param("batchId"), 10, 64)
	if err != nil || bid <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的照片组 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM album_batches WHERE id = ?`, bid).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "照片组不存在"})
		return
	}

	v := visitorID(c)
	var already int
	_ = q.QueryRow(`SELECT COUNT(*) FROM album_batch_likes WHERE batch_id = ? AND visitor = ?`, bid, v).Scan(&already)

	liked := false
	if already > 0 {
		_, _ = q.Exec(`DELETE FROM album_batch_likes WHERE batch_id = ? AND visitor = ?`, bid, v)
		_, _ = q.Exec(`UPDATE album_batches SET likes = GREATEST(likes - 1, 0) WHERE id = ?`, bid)
	} else {
		if _, err := q.Exec(`INSERT INTO album_batch_likes (batch_id, visitor) VALUES (?, ?) ON CONFLICT DO NOTHING`, bid, v); err == nil {
			_, _ = q.Exec(`UPDATE album_batches SET likes = likes + 1 WHERE id = ?`, bid)
			liked = true
		}
	}

	var likes int
	_ = q.QueryRow(`SELECT likes FROM album_batches WHERE id = ?`, bid).Scan(&likes)
	c.JSON(http.StatusOK, gin.H{"liked": liked, "likes": likes})
}

// handleViewAlbumBatch POST /api/albums/batches/:batchId/view（按访客 Cookie 去重计数）
func handleViewAlbumBatch(c *gin.Context) {
	bid, err := strconv.ParseInt(c.Param("batchId"), 10, 64)
	if err != nil || bid <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的照片组 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM album_batches WHERE id = ?`, bid).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "照片组不存在"})
		return
	}
	v := visitorID(c)
	res, err := q.Exec(`INSERT INTO album_batch_views (batch_id, visitor) VALUES (?, ?) ON CONFLICT DO NOTHING`, bid, v)
	if err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			_, _ = q.Exec(`UPDATE album_batches SET views = views + 1 WHERE id = ?`, bid)
		}
	}
	var views int
	_ = q.QueryRow(`SELECT views FROM album_batches WHERE id = ?`, bid).Scan(&views)
	c.JSON(http.StatusOK, gin.H{"views": views})
}

// handleLikeAlbumPhoto POST /api/albums/photos/:photoId/like
func handleLikeAlbumPhoto(c *gin.Context) {
	pid, err := strconv.ParseInt(c.Param("photoId"), 10, 64)
	if err != nil || pid <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的照片 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM album_photos WHERE id = ?`, pid).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "照片不存在"})
		return
	}

	v := visitorID(c)
	var already int
	_ = q.QueryRow(`SELECT COUNT(*) FROM album_photo_likes WHERE photo_id = ? AND visitor = ?`, pid, v).Scan(&already)

	liked := false
	if already > 0 {
		_, _ = q.Exec(`DELETE FROM album_photo_likes WHERE photo_id = ? AND visitor = ?`, pid, v)
		_, _ = q.Exec(`UPDATE album_photos SET likes = GREATEST(likes - 1, 0) WHERE id = ?`, pid)
	} else {
		if _, err := q.Exec(`INSERT INTO album_photo_likes (photo_id, visitor) VALUES (?, ?) ON CONFLICT DO NOTHING`, pid, v); err == nil {
			_, _ = q.Exec(`UPDATE album_photos SET likes = likes + 1 WHERE id = ?`, pid)
			liked = true
		}
	}

	var likes int
	_ = q.QueryRow(`SELECT likes FROM album_photos WHERE id = ?`, pid).Scan(&likes)
	c.JSON(http.StatusOK, gin.H{"liked": liked, "likes": likes})
}

// ---------- 相册评论 & 照片组评论（复用两级评论树） ----------

const albumCommentFields = `
	c.id, c.album_id AS post_id, c.user_id, c.parent_id, c.reply_to_user_id, c.content, c.created_at,
	COALESCE(NULLIF(au.nickname,''), SPLIT_PART(au.email,'@',1), '') AS author_nick,
	COALESCE(au.avatar,'') AS author_avatar, COALESCE(au.role,'user') AS author_role,
	COALESCE(au.user_id,'') AS author_uid, COALESCE(au.level,1) AS author_level,
	COALESCE(NULLIF(ru.nickname,''), SPLIT_PART(ru.email,'@',1), '') AS reply_nick,
	COALESCE(ru.avatar,'') AS reply_avatar, COALESCE(ru.role,'user') AS reply_role,
	COALESCE(ru.user_id,'') AS reply_uid, COALESCE(ru.level,1) AS reply_level`

const batchCommentFields = `
	c.id, c.batch_id AS post_id, c.user_id, c.parent_id, c.reply_to_user_id, c.content, c.created_at,
	COALESCE(NULLIF(au.nickname,''), SPLIT_PART(au.email,'@',1), '') AS author_nick,
	COALESCE(au.avatar,'') AS author_avatar, COALESCE(au.role,'user') AS author_role,
	COALESCE(au.user_id,'') AS author_uid, COALESCE(au.level,1) AS author_level,
	COALESCE(NULLIF(ru.nickname,''), SPLIT_PART(ru.email,'@',1), '') AS reply_nick,
	COALESCE(ru.avatar,'') AS reply_avatar, COALESCE(ru.role,'user') AS reply_role,
	COALESCE(ru.user_id,'') AS reply_uid, COALESCE(ru.level,1) AS reply_level`

func queryAlbumCommentByID(id int64) (*commentRow, error) {
	row := q.QueryRow(
		`SELECT `+albumCommentFields+`
		 FROM album_comments c
		 LEFT JOIN users au ON au.id = c.user_id
		 LEFT JOIN users ru ON ru.id = c.reply_to_user_id
		 WHERE c.id = ?`, id)
	return scanComment(row)
}

func queryBatchCommentByID(id int64) (*commentRow, error) {
	row := q.QueryRow(
		`SELECT `+batchCommentFields+`
		 FROM album_batch_comments c
		 LEFT JOIN users au ON au.id = c.user_id
		 LEFT JOIN users ru ON ru.id = c.reply_to_user_id
		 WHERE c.id = ?`, id)
	return scanComment(row)
}

// handleListAlbumComments GET /api/albums/:id/comments
func handleListAlbumComments(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的相册 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM albums WHERE id = ?`, id).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
		return
	}

	rows, err := q.Query(
		`SELECT `+albumCommentFields+`
		 FROM album_comments c
		 LEFT JOIN users au ON au.id = c.user_id
		 LEFT JOIN users ru ON ru.id = c.reply_to_user_id
		 WHERE c.album_id = ?
		 ORDER BY c.id DESC LIMIT 300`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询评论失败"})
		return
	}
	defer rows.Close()

	raw := []*commentRow{}
	for rows.Next() {
		r, err := scanComment(rows)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询评论失败"})
			return
		}
		raw = append(raw, r)
	}
	for i, j := 0, len(raw)-1; i < j; i, j = i+1, j-1 {
		raw[i], raw[j] = raw[j], raw[i]
	}

	var total int64
	_ = q.QueryRow(`SELECT COUNT(*) FROM album_comments WHERE album_id = ?`, id).Scan(&total)
	c.JSON(http.StatusOK, gin.H{"items": assembleCommentTree(raw), "total": total})
}

// handleCreateAlbumComment POST /api/albums/:id/comments（需登录）
func handleCreateAlbumComment(c *gin.Context) {
	me := authUser(c)
	if me == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的相册 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM albums WHERE id = ?`, id).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
		return
	}

	var req struct {
		Content  string `json:"content"`
		ParentID int64  `json:"parentId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论内容不能为空"})
		return
	}
	if utf8.RuneCountInString(content) > maxCommentLen {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论最多 2000 字"})
		return
	}

	var parentID, replyToID int64
	if req.ParentID > 0 {
		pc, err := queryAlbumCommentByID(req.ParentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "要回复的评论不存在"})
			return
		}
		if pc.PostID != id {
			c.JSON(http.StatusBadRequest, gin.H{"error": "要回复的评论不属于该相册"})
			return
		}
		if pc.ParentID > 0 {
			parentID = pc.ParentID
		} else {
			parentID = pc.ID
		}
		replyToID = pc.UserID
	}

	newID, err := insertReturningID(
		`INSERT INTO album_comments (album_id, user_id, parent_id, reply_to_user_id, content)
		 VALUES (?, ?, ?, ?, ?) RETURNING id`,
		id, me.ID, nullInt64(parentID), nullInt64(replyToID), content,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发表失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "id": newID, "parentId": parentID})
}

// handleListBatchComments GET /api/albums/batches/:batchId/comments
func handleListBatchComments(c *gin.Context) {
	bid, err := strconv.ParseInt(c.Param("batchId"), 10, 64)
	if err != nil || bid <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的照片组 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM album_batches WHERE id = ?`, bid).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "照片组不存在"})
		return
	}

	rows, err := q.Query(
		`SELECT `+batchCommentFields+`
		 FROM album_batch_comments c
		 LEFT JOIN users au ON au.id = c.user_id
		 LEFT JOIN users ru ON ru.id = c.reply_to_user_id
		 WHERE c.batch_id = ?
		 ORDER BY c.id DESC LIMIT 300`, bid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询评论失败"})
		return
	}
	defer rows.Close()

	raw := []*commentRow{}
	for rows.Next() {
		r, err := scanComment(rows)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询评论失败"})
			return
		}
		raw = append(raw, r)
	}
	for i, j := 0, len(raw)-1; i < j; i, j = i+1, j-1 {
		raw[i], raw[j] = raw[j], raw[i]
	}

	var total int64
	_ = q.QueryRow(`SELECT COUNT(*) FROM album_batch_comments WHERE batch_id = ?`, bid).Scan(&total)
	c.JSON(http.StatusOK, gin.H{"items": assembleCommentTree(raw), "total": total})
}

// handleCreateBatchComment POST /api/albums/batches/:batchId/comments（需登录）
func handleCreateBatchComment(c *gin.Context) {
	me := authUser(c)
	if me == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}
	bid, err := strconv.ParseInt(c.Param("batchId"), 10, 64)
	if err != nil || bid <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的照片组 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM album_batches WHERE id = ?`, bid).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "照片组不存在"})
		return
	}

	var req struct {
		Content  string `json:"content"`
		ParentID int64  `json:"parentId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论内容不能为空"})
		return
	}
	if utf8.RuneCountInString(content) > maxCommentLen {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论最多 2000 字"})
		return
	}

	var parentID, replyToID int64
	if req.ParentID > 0 {
		pc, err := queryBatchCommentByID(req.ParentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "要回复的评论不存在"})
			return
		}
		if pc.PostID != bid {
			c.JSON(http.StatusBadRequest, gin.H{"error": "要回复的评论不属于这组照片"})
			return
		}
		if pc.ParentID > 0 {
			parentID = pc.ParentID
		} else {
			parentID = pc.ID
		}
		replyToID = pc.UserID
	}

	newID, err := insertReturningID(
		`INSERT INTO album_batch_comments (batch_id, user_id, parent_id, reply_to_user_id, content)
		 VALUES (?, ?, ?, ?, ?) RETURNING id`,
		bid, me.ID, nullInt64(parentID), nullInt64(replyToID), content,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发表失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "id": newID, "parentId": parentID})
}

// ---------- 站长管理接口（仅 admin） ----------

// handleAdminCreateAlbum POST /api/admin/albums
func handleAdminCreateAlbum(c *gin.Context) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Cover       string `json:"cover"`
		Pinned      bool   `json:"pinned"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "相册标题不能为空"})
		return
	}
	if utf8.RuneCountInString(title) > albumTitleMax {
		c.JSON(http.StatusBadRequest, gin.H{"error": "相册标题最多 80 字"})
		return
	}
	desc := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(desc) > albumDescMax {
		c.JSON(http.StatusBadRequest, gin.H{"error": "相册描述最多 600 字"})
		return
	}
	cover := strings.TrimSpace(req.Cover)
	if cover != "" && !isSafeImageURL(cover) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "封面地址不合法"})
		return
	}

	if req.Pinned {
		_, _ = q.Exec(`UPDATE albums SET pinned = FALSE WHERE pinned = TRUE`)
	}

	now := time.Now()
	id, err := insertReturningID(
		`INSERT INTO albums (title, description, cover, pinned, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?) RETURNING id`,
		title, desc, cover, req.Pinned, now, now,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建相册失败"})
		return
	}

	a, err := scanAlbum(q.QueryRow(albumSelect+` WHERE a.id = ?`, visitorID(c), id))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"id": id})
		return
	}
	c.JSON(http.StatusOK, a)
}

// handleAdminUpdateAlbum PUT /api/admin/albums/:id
func handleAdminUpdateAlbum(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的相册 ID"})
		return
	}
	var curTitle, curDesc, curCover string
	var curPinned bool
	if err := q.QueryRow(`SELECT title, description, cover, pinned FROM albums WHERE id = ?`, id).
		Scan(&curTitle, &curDesc, &curCover, &curPinned); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Cover       *string `json:"cover"`
		Pinned      *bool   `json:"pinned"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "相册标题不能为空"})
			return
		}
		if utf8.RuneCountInString(t) > albumTitleMax {
			c.JSON(http.StatusBadRequest, gin.H{"error": "相册标题最多 80 字"})
			return
		}
		curTitle = t
	}
	if req.Description != nil {
		d := strings.TrimSpace(*req.Description)
		if utf8.RuneCountInString(d) > albumDescMax {
			c.JSON(http.StatusBadRequest, gin.H{"error": "相册描述最多 600 字"})
			return
		}
		curDesc = d
	}
	if req.Cover != nil {
		cv := strings.TrimSpace(*req.Cover)
		if cv != "" && !isSafeImageURL(cv) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "封面地址不合法"})
			return
		}
		curCover = cv
	}
	if req.Pinned != nil {
		curPinned = *req.Pinned
		if curPinned {
			_, _ = q.Exec(`UPDATE albums SET pinned = FALSE WHERE pinned = TRUE AND id <> ?`, id)
		}
	}

	if _, err := q.Exec(
		`UPDATE albums SET title = ?, description = ?, cover = ?, pinned = ?, updated_at = ? WHERE id = ?`,
		curTitle, curDesc, curCover, curPinned, time.Now(), id,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	a, err := scanAlbum(q.QueryRow(albumSelect+` WHERE a.id = ?`, visitorID(c), id))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	c.JSON(http.StatusOK, a)
}

// handleAdminDeleteAlbum DELETE /api/admin/albums/:id
func handleAdminDeleteAlbum(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的相册 ID"})
		return
	}
	_, _ = q.Exec(`DELETE FROM album_photo_likes WHERE photo_id IN (SELECT id FROM album_photos WHERE album_id = ?)`, id)
	_, _ = q.Exec(`DELETE FROM album_batch_likes WHERE batch_id IN (SELECT id FROM album_batches WHERE album_id = ?)`, id)
	_, _ = q.Exec(`DELETE FROM album_batch_comments WHERE batch_id IN (SELECT id FROM album_batches WHERE album_id = ?)`, id)
	_, _ = q.Exec(`DELETE FROM album_photos WHERE album_id = ?`, id)
	_, _ = q.Exec(`DELETE FROM album_batches WHERE album_id = ?`, id)
	_, _ = q.Exec(`DELETE FROM album_likes WHERE album_id = ?`, id)
	_, _ = q.Exec(`DELETE FROM album_comments WHERE album_id = ?`, id)
	res, err := q.Exec(`DELETE FROM albums WHERE id = ?`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// handleAdminAddAlbumPhotos POST /api/admin/albums/:id/photos
// 按组上传：{ description, takenAt, photos: [{ url, name }] }
// 创建一个 album_batches 组记录（存整组描述），并为每张照片存独立名称（name）。
func handleAdminAddAlbumPhotos(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的相册 ID"})
		return
	}
	var exists int
	if err := q.QueryRow(`SELECT COUNT(*) FROM albums WHERE id = ?`, id).Scan(&exists); err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
		return
	}

	var req struct {
		Description string `json:"description"`
		TakenAt     string `json:"takenAt"`
		Photos      []struct {
			URL     string `json:"url"`
			Name    string `json:"name"`
			Caption string `json:"caption"`
			TakenAt string `json:"takenAt"`
		} `json:"photos"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Photos) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请至少上传一张照片"})
		return
	}
	if len(req.Photos) > 30 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "单次最多上传 30 张照片"})
		return
	}

	groupDesc := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(groupDesc) > batchDescMax {
		c.JSON(http.StatusBadRequest, gin.H{"error": "这组照片的描述最多 1000 字"})
		return
	}

	rawTime := req.TakenAt
	if rawTime == "" && len(req.Photos) > 0 {
		rawTime = req.Photos[0].TakenAt
	}
	taken := parseTakenAt(rawTime)
	now := time.Now()

	batchID, err := insertReturningID(
		`INSERT INTO album_batches (album_id, description, taken_at, created_at)
		 VALUES (?, ?, ?, ?) RETURNING id`,
		id, groupDesc, taken, now,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建照片组失败"})
		return
	}

	created := make([]AlbumPhoto, 0, len(req.Photos))
	for _, item := range req.Photos {
		u := strings.TrimSpace(item.URL)
		if !isSafeImageURL(u) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "存在不合法的图片地址"})
			return
		}
		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = strings.TrimSpace(item.Caption)
		}
		if utf8.RuneCountInString(name) > photoNameMax {
			c.JSON(http.StatusBadRequest, gin.H{"error": "单张图片名称最多 120 字"})
			return
		}
		pid, err := insertReturningID(
			`INSERT INTO album_photos (album_id, batch_id, url, caption, taken_at, created_at)
			 VALUES (?, ?, ?, ?, ?, ?) RETURNING id`,
			id, batchID, u, name, taken, now,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存照片失败"})
			return
		}
		created = append(created, AlbumPhoto{
			ID:        pid,
			AlbumID:   id,
			BatchID:   batchID,
			URL:       u,
			Name:      name,
			Caption:   name,
			TakenAt:   taken,
			CreatedAt: now,
		})
	}

	_, _ = q.Exec(`UPDATE albums SET updated_at = ? WHERE id = ?`, now, id)
	c.JSON(http.StatusOK, gin.H{"batchId": batchID, "items": created})
}

// handleAdminDeleteAlbumBatch DELETE /api/admin/albums/batches/:batchId
func handleAdminDeleteAlbumBatch(c *gin.Context) {
	bid, err := strconv.ParseInt(c.Param("batchId"), 10, 64)
	if err != nil || bid <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的照片组 ID"})
		return
	}
	_, _ = q.Exec(`DELETE FROM album_photo_likes WHERE photo_id IN (SELECT id FROM album_photos WHERE batch_id = ?)`, bid)
	_, _ = q.Exec(`DELETE FROM album_photos WHERE batch_id = ?`, bid)
	_, _ = q.Exec(`DELETE FROM album_batch_likes WHERE batch_id = ?`, bid)
	_, _ = q.Exec(`DELETE FROM album_batch_comments WHERE batch_id = ?`, bid)
	res, err := q.Exec(`DELETE FROM album_batches WHERE id = ?`, bid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除照片组失败"})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "照片组不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// handleAdminDeleteAlbumPhoto DELETE /api/admin/albums/photos/:photoId
func handleAdminDeleteAlbumPhoto(c *gin.Context) {
	pid, err := strconv.ParseInt(c.Param("photoId"), 10, 64)
	if err != nil || pid <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的照片 ID"})
		return
	}
	var batchID int64
	_ = q.QueryRow(`SELECT batch_id FROM album_photos WHERE id = ?`, pid).Scan(&batchID)

	_, _ = q.Exec(`DELETE FROM album_photo_likes WHERE photo_id = ?`, pid)
	res, err := q.Exec(`DELETE FROM album_photos WHERE id = ?`, pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除照片失败"})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "照片不存在"})
		return
	}
	// 如果该照片组已空，一并清理
	if batchID > 0 {
		var left int
		if q.QueryRow(`SELECT COUNT(*) FROM album_photos WHERE batch_id = ?`, batchID).Scan(&left) == nil && left == 0 {
			_, _ = q.Exec(`DELETE FROM album_batch_likes WHERE batch_id = ?`, batchID)
			_, _ = q.Exec(`DELETE FROM album_batch_comments WHERE batch_id = ?`, batchID)
			_, _ = q.Exec(`DELETE FROM album_batches WHERE id = ?`, batchID)
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
