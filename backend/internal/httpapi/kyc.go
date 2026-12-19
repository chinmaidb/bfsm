package httpapi

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
	"schemeapp/backend/internal/uploader"
)

const kycChunkSize int64 = 8 << 20
const maxKYCSize int64 = 100 << 20

type beginKYCRequest struct {
	Title       string `json:"title"`
	KYCType     string `json:"kycType"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	FileSize    int64  `json:"fileSize"`
}

func randomSlug() (string, error) {
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (a *API) kycUploader() (*uploader.Client, error) {
	if a.uploader == nil {
		return nil, echo.NewHTTPError(http.StatusServiceUnavailable, "KYC storage is not configured")
	}
	return a.uploader, nil
}

func (a *API) authorizeMember(c *echo.Context, memberID string) error {
	claims, err := a.requestClaims(c)
	if err != nil {
		return err
	}
	if claims.Type() == "company" {
		return nil
	}
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM members m WHERE m.id=$1 AND m.user_id=$2 AND m.active)`
	if claims.Type() == "promoter" {
		query = `SELECT EXISTS(SELECT 1 FROM members m JOIN promoters p ON p.id=m.promoter_id WHERE m.id=$1 AND p.user_id=$2 AND p.active)`
	}
	if err = a.service.DB.QueryRowContext(c.Request().Context(), query, memberID, claims.Subject).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return echo.NewHTTPError(http.StatusForbidden, "not authorized for this member")
	}
	return nil
}

func (a *API) beginKYCUpload(c *echo.Context) error {
	memberID := c.Param("memberId")
	if err := a.authorizeMember(c, memberID); err != nil {
		return err
	}
	var req beginKYCRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(400, "invalid KYC upload")
	}
	req.Title = strings.TrimSpace(req.Title)
	req.FileName = filepath.Base(strings.TrimSpace(req.FileName))
	req.ContentType = strings.TrimSpace(req.ContentType)
	if req.Title == "" || len(req.Title) > 120 || (req.KYCType != "aadhaar" && req.KYCType != "pan" && req.KYCType != "voter_id") || req.FileName == "." || req.FileSize < 1 || req.FileSize > maxKYCSize {
		return echo.NewHTTPError(400, "title, KYC document type, filename, and a file up to 100 MiB are required")
	}
	if !strings.HasPrefix(req.ContentType, "image/") && req.ContentType != "application/pdf" {
		return echo.NewHTTPError(400, "only image and PDF documents are supported")
	}
	client, err := a.kycUploader()
	if err != nil {
		return err
	}
	slug, err := randomSlug()
	if err != nil {
		return err
	}
	partCount := int((req.FileSize + kycChunkSize - 1) / kycChunkSize)
	folder := client.FolderPath("kyc", memberID)
	initResp, err := client.InitChunkedUpload(c.Request().Context(), folder, req.FileName, req.ContentType, req.FileSize, partCount)
	if err != nil {
		return err
	}
	claims, _ := a.requestClaims(c)
	_, err = a.service.DB.ExecContext(c.Request().Context(), `INSERT INTO kyc_upload_sessions(slug,member_id,upload_id,object_key,title,kyc_type,file_name,content_type,file_size,part_size,initiated_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, slug, memberID, initResp.UploadID, folder, req.Title, req.KYCType, req.FileName, req.ContentType, req.FileSize, kycChunkSize, claims.Subject)
	if err != nil {
		_ = client.AbortChunkedUpload(c.Request().Context(), initResp.UploadID)
		return err
	}
	return c.JSON(http.StatusCreated, map[string]any{"slug": slug, "partSize": kycChunkSize, "partCount": partCount})
}

func (a *API) uploadKYCPart(c *echo.Context) error {
	memberID, slug := c.Param("memberId"), c.Param("slug")
	if err := a.authorizeMember(c, memberID); err != nil {
		return err
	}
	var uploadID string
	var size, partSize int64
	if err := a.service.DB.QueryRowContext(c.Request().Context(), `SELECT upload_id,file_size,part_size FROM kyc_upload_sessions WHERE slug=$1 AND member_id=$2`, slug, memberID).Scan(&uploadID, &size, &partSize); err != nil {
		return serviceError(err)
	}
	n, parseErr := strconv.Atoi(c.Param("partNumber"))
	if parseErr != nil || n < 1 || int64(n) > (size+partSize-1)/partSize {
		return echo.NewHTTPError(400, "invalid part number")
	}
	client, err := a.kycUploader()
	if err != nil {
		return err
	}
	if err := client.UploadChunk(c.Request().Context(), uploadID, n-1, c.Request().Body, c.Request().ContentLength); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"partNumber": n})
}

func (a *API) abortKYCUpload(c *echo.Context) error {
	memberID, slug := c.Param("memberId"), c.Param("slug")
	if err := a.authorizeMember(c, memberID); err != nil {
		return err
	}
	var uploadID string
	if err := a.service.DB.QueryRowContext(c.Request().Context(), `SELECT upload_id FROM kyc_upload_sessions WHERE slug=$1 AND member_id=$2`, slug, memberID).Scan(&uploadID); err != nil {
		return serviceError(err)
	}
	if client, err := a.kycUploader(); err == nil && uploadID != "" {
		_ = client.AbortChunkedUpload(c.Request().Context(), uploadID)
	}
	if _, err := a.service.DB.ExecContext(c.Request().Context(), `DELETE FROM kyc_upload_sessions WHERE slug=$1 AND member_id=$2`, slug, memberID); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (a *API) completeKYCUpload(c *echo.Context) error {
	memberID, slug := c.Param("memberId"), c.Param("slug")
	if err := a.authorizeMember(c, memberID); err != nil {
		return err
	}
	var uploadID, title, kycType, fileName, contentType string
	var size int64
	var uploaderID sql.NullString
	err := a.service.DB.QueryRowContext(c.Request().Context(), `SELECT upload_id,title,kyc_type,file_name,content_type,file_size,initiated_by::text FROM kyc_upload_sessions WHERE slug=$1 AND member_id=$2`, slug, memberID).Scan(&uploadID, &title, &kycType, &fileName, &contentType, &size, &uploaderID)
	if err != nil {
		return serviceError(err)
	}
	client, err := a.kycUploader()
	if err != nil {
		return err
	}
	rec, err := client.CompleteChunkedUpload(c.Request().Context(), uploadID)
	if err != nil {
		return err
	}
	if rec.SizeBytes != size {
		_ = client.Delete(c.Request().Context(), rec.ID)
		return echo.NewHTTPError(400, "uploaded file size does not match the declared size")
	}
	tx, err := a.service.DB.BeginTx(c.Request().Context(), nil)
	if err != nil {
		_ = client.Delete(c.Request().Context(), rec.ID)
		return err
	}
	defer tx.Rollback()
	var docID string
	err = tx.QueryRowContext(c.Request().Context(), `INSERT INTO kyc_documents(slug,member_id,title,kyc_type,file_name,content_type,file_size,object_key,uploaded_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8,NULLIF($9,'')::uuid) RETURNING id::text`, slug, memberID, title, kycType, fileName, contentType, size, rec.ID, uploaderID.String).Scan(&docID)
	if err != nil {
		_ = client.Delete(c.Request().Context(), rec.ID)
		return err
	}
	_, err = tx.ExecContext(c.Request().Context(), `INSERT INTO audit_entries(actor_user_id,action,entity_type,entity_id,request_id,after_state) VALUES(NULLIF($1,'')::uuid,'kyc_document_uploaded','kyc_documents',$2,$3,jsonb_build_object('memberId',$4,'title',$5,'kycType',$6,'slug',$7,'fileName',$8,'contentType',$9,'fileSize',$10,'objectKey',$11))`, uploaderID.String, docID, c.Request().Header.Get("X-Request-ID"), memberID, title, kycType, slug, fileName, contentType, size, rec.ID)
	if err != nil {
		_ = client.Delete(c.Request().Context(), rec.ID)
		return err
	}
	if _, err = tx.ExecContext(c.Request().Context(), `DELETE FROM kyc_upload_sessions WHERE slug=$1 AND member_id=$2`, slug, memberID); err != nil {
		_ = client.Delete(c.Request().Context(), rec.ID)
		return err
	}
	if err = tx.Commit(); err != nil {
		_ = client.Delete(c.Request().Context(), rec.ID)
		return err
	}
	return c.JSON(http.StatusCreated, map[string]any{"id": docID, "slug": slug, "title": title, "kycType": kycType, "fileName": fileName, "contentType": contentType, "fileSize": size})
}

func (a *API) listKYCDocuments(c *echo.Context) error {
	memberID := c.Param("memberId")
	if err := a.authorizeMember(c, memberID); err != nil {
		return err
	}
	rows, err := a.service.DB.QueryContext(c.Request().Context(), `SELECT id::text,slug,title,kyc_type,file_name,content_type,file_size,uploaded_by::text,created_at FROM kyc_documents WHERE member_id=$1 ORDER BY created_at DESC`, memberID)
	if err != nil {
		return err
	}
	defer rows.Close()
	type item struct {
		ID          string  `json:"id"`
		Slug        string  `json:"slug"`
		Title       string  `json:"title"`
		KYCType     *string `json:"kycType"`
		FileName    string  `json:"fileName"`
		ContentType string  `json:"contentType"`
		FileSize    int64   `json:"fileSize"`
		UploadedBy  *string `json:"uploadedBy"`
		CreatedAt   any     `json:"createdAt"`
	}
	items := []item{}
	for rows.Next() {
		var v item
		if err = rows.Scan(&v.ID, &v.Slug, &v.Title, &v.KYCType, &v.FileName, &v.ContentType, &v.FileSize, &v.UploadedBy, &v.CreatedAt); err != nil {
			return err
		}
		items = append(items, v)
	}
	return c.JSON(http.StatusOK, items)
}

func (a *API) downloadKYCDocument(c *echo.Context) error {
	memberID, slug := c.Param("memberId"), c.Param("slug")
	if err := a.authorizeMember(c, memberID); err != nil {
		return err
	}
	var key, fileName, contentType string
	if err := a.service.DB.QueryRowContext(c.Request().Context(), `SELECT object_key,file_name,content_type FROM kyc_documents WHERE member_id=$1 AND slug=$2`, memberID, slug).Scan(&key, &fileName, &contentType); err != nil {
		return serviceError(err)
	}
	client, err := a.kycUploader()
	if err != nil {
		return err
	}
	stream, remoteContentType, contentLength, _, err := client.Download(c.Request().Context(), key)
	if err != nil {
		return err
	}
	defer stream.Close()
	if contentType == "" {
		contentType = remoteContentType
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	safeName := strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(fileName)
	c.Response().Header().Set("Content-Disposition", `attachment; filename="`+safeName+`"`)
	if contentLength > 0 {
		c.Response().Header().Set(echo.HeaderContentLength, strconv.FormatInt(contentLength, 10))
	}
	return c.Stream(http.StatusOK, contentType, stream)
}
