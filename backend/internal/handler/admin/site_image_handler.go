package admin

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

type SiteImageHandler struct {
	siteImageService *service.SiteImageService
}

func NewSiteImageHandler(siteImageService *service.SiteImageService) *SiteImageHandler {
	return &SiteImageHandler{siteImageService: siteImageService}
}

func (h *SiteImageHandler) UploadImage(c *gin.Context) {
	purpose, data, err := readSiteImageMultipart(c)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	image, err := h.siteImageService.UploadImage(c.Request.Context(), purpose, data)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SiteImageFromDomain(image))
}

func (h *SiteImageHandler) GetImage(c *gin.Context) {
	setSiteImageResponseHeaders(c)
	imageID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || imageID <= 0 {
		response.ErrorFrom(c, domain.ErrSiteImageNotFound)
		return
	}
	content, err := h.siteImageService.GetAdminImage(c.Request.Context(), imageID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Data(http.StatusOK, content.ContentType, content.Data)
}

func readSiteImageMultipart(c *gin.Context) (string, []byte, error) {
	limit := int64(domain.AnnouncementImageUploadBodyLimit)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	defer func() { _ = c.Request.Body.Close() }()

	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return "", nil, domain.ErrSiteImageRequestTooLarge
		}
		return "", nil, domain.ErrSiteImageInvalid.WithMetadata(map[string]string{"field": "body"})
	}
	mediaType, params, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
		return "", nil, domain.ErrSiteImageInvalid.WithMetadata(map[string]string{"field": "body"})
	}

	reader := multipart.NewReader(bytes.NewReader(raw), params["boundary"])
	var purpose string
	var fileData []byte
	var purposeFound bool
	var fileFound bool
	for {
		part, partErr := reader.NextPart()
		if errors.Is(partErr, io.EOF) {
			break
		}
		if partErr != nil {
			return "", nil, domain.ErrSiteImageInvalid.WithMetadata(map[string]string{"field": "body"})
		}
		switch part.FormName() {
		case "purpose":
			if !purposeFound {
				value, readErr := io.ReadAll(io.LimitReader(part, 65))
				if readErr != nil {
					_ = part.Close()
					return "", nil, domain.ErrSiteImageInvalid.WithMetadata(map[string]string{"field": "purpose"})
				}
				purpose = strings.TrimSpace(string(value))
				purposeFound = true
			}
		case "file":
			if !fileFound {
				value, readErr := io.ReadAll(part)
				if readErr != nil {
					_ = part.Close()
					return "", nil, domain.ErrSiteImageInvalid.WithMetadata(map[string]string{"field": "file"})
				}
				fileData = value
				fileFound = true
			}
		}
		_ = part.Close()
	}
	if !purposeFound {
		return "", nil, domain.ErrSiteImagePurposeInvalid.WithMetadata(map[string]string{"field": "purpose"})
	}
	if !fileFound {
		return "", nil, domain.ErrSiteImageInvalid.WithMetadata(map[string]string{"field": "file"})
	}
	return purpose, fileData, nil
}

func setSiteImageResponseHeaders(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
}
