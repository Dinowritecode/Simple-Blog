package main

// ============================================================
// albums.go —— 相册功能
//
// 权限设计：
//   · 浏览相册、点赞（相册 / 单张照片）：公开（按 blog_visitor Cookie 去重）
//   · 评论 / 回复：需登录（复用文章与说说的两级评论结构）
//   · 创建/编辑/置顶/删除相册、上传/删除照片：仅站长（adminMiddleware）
//
// 展示设计：
//   · GET /api/albums      返回置顶相册（附前 4 张照片预览）+ 其他相册列表
//   · GET /api/albums/:id  返回完整相册、全部照片（按 taken_at 倒序）与最近 371 天热力图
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
	photoCaptionMax = 500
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

// AlbumPhoto 相册里的单张照片
type AlbumPhoto struct {
	ID        int64     `json:"id"`
	AlbumID   int64     `json:"albumId"`
	URL       string    `json:"url"`
	Caption   string    `json:"caption"`
	TakenAt   time.Time `json:"takenAt"`
	Likes     int       `json:"likes"`
	Liked     bool      `json:"liked"`
	CreatedAt time.Time `json:"createdAt"`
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

func queryAlbumPhotos(albumID int64, visitor string, limit int) ([]AlbumPhoto, error) {
	sqlStr := `SELECT p.id, p.album_id, p.url, p.caption, p.taken_at, p.likes,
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
		if err := rows.Scan(&p.ID, &p.AlbumID, &p.URL, &p.Caption, &p.TakenAt, &p.Likes, &p.Liked, &p.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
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

// ---------- 公开接口：相册列表 / 详情 / 点赞 ----------

// handleListAlbums GET /api/albums
// 返回置顶相册（含前 4 张照片预览）以及其余相册列表。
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
// 返回完整相册信息、全部照片（时间倒序）以及 371 天活跃度热力图数据。
func handleGetAlbum(c *gin.Context) {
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

	photos, err := queryAlbumPhotos(a.ID, v, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "加载照片失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"album":    a,
		"photos":   photos,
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

// ---------- 相册评论（复用两级评论树） ----------

const albumCommentFields = `
	c.id, c.album_id AS post_id, c.user_id, c.parent_id, c.reply_to_user_id, c.content, c.created_at,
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
	_, _ = q.Exec(`DELETE FROM album_photos WHERE album_id = ?`, id)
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
// 支持单张或批量上传照片记录：{ photos: [{ url, caption, takenAt }] }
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
		Photos []struct {
			URL     string `json:"url"`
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

	created := make([]AlbumPhoto, 0, len(req.Photos))
	now := time.Now()
	for _, item := range req.Photos {
		u := strings.TrimSpace(item.URL)
		if !isSafeImageURL(u) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "存在不合法的图片地址"})
			return
		}
		capText := strings.TrimSpace(item.Caption)
		if utf8.RuneCountInString(capText) > photoCaptionMax {
			c.JSON(http.StatusBadRequest, gin.H{"error": "照片描述最多 500 字"})
			return
		}
		taken := parseTakenAt(item.TakenAt)
		pid, err := insertReturningID(
			`INSERT INTO album_photos (album_id, url, caption, taken_at, created_at)
			 VALUES (?, ?, ?, ?, ?) RETURNING id`,
			id, u, capText, taken, now,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存照片失败"})
			return
		}
		created = append(created, AlbumPhoto{
			ID:        pid,
			AlbumID:   id,
			URL:       u,
			Caption:   capText,
			TakenAt:   taken,
			CreatedAt: now,
		})
	}

	_, _ = q.Exec(`UPDATE albums SET updated_at = ? WHERE id = ?`, now, id)
	c.JSON(http.StatusOK, gin.H{"items": created})
}

// handleAdminDeleteAlbumPhoto DELETE /api/admin/albums/photos/:photoId
func handleAdminDeleteAlbumPhoto(c *gin.Context) {
	pid, err := strconv.ParseInt(c.Param("photoId"), 10, 64)
	if err != nil || pid <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "非法的照片 ID"})
		return
	}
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
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
