package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/stretchr/testify/require"
)

func TestAdminSiteConfigHandlers(t *testing.T) {
	stack := newAdminSiteTestStack()
	router := newAdminSiteTestRouter(stack)

	emptyResp := adminSiteRequest(t, router, http.MethodGet, "/api/v1/admin/site/contact-entries", "", nil)
	require.Equal(t, http.StatusOK, emptyResp.Code)
	emptyEnvelope := decodeAdminSiteEnvelope(t, emptyResp.Body.Bytes())
	var emptyContacts dto.SiteContactEntriesResponse
	require.NoError(t, json.Unmarshal(emptyEnvelope.Data, &emptyContacts))
	require.Empty(t, emptyContacts.Items)
	require.Contains(t, string(emptyEnvelope.Data), `"items":[]`)

	missingItems := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/contact-entries",
		"application/json",
		[]byte(`{}`),
	)
	require.Equal(t, http.StatusBadRequest, missingItems.Code)
	require.Equal(t, domain.ErrSiteContactEntryInvalid.Reason, decodeAdminSiteEnvelope(t, missingItems.Body.Bytes()).Reason)

	invalidURL := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/contact-entries",
		"application/json",
		[]byte(`{"items":[{"id":"contact-1","type":"link","label":"客服","value":"javascript:alert(1)","qr_image_id":null,"enabled":true}]}`),
	)
	require.Equal(t, http.StatusBadRequest, invalidURL.Code)
	invalidEnvelope := decodeAdminSiteEnvelope(t, invalidURL.Body.Bytes())
	require.Equal(t, domain.ErrSiteContactEntryInvalid.Reason, invalidEnvelope.Reason)
	require.Equal(t, "value", invalidEnvelope.Metadata["field"])
	require.Equal(t, "0", invalidEnvelope.Metadata["index"])

	pngData := adminSiteTestPNG(t, 3, 2)
	uploadBody, uploadContentType := adminSiteMultipartBody(
		t,
		domain.SiteImagePurposeContactQR,
		true,
		pngData,
		true,
	)
	uploadResp := adminSiteRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/admin/site/images",
		uploadContentType,
		uploadBody.Bytes(),
	)
	require.Equal(t, http.StatusOK, uploadResp.Code)
	var uploaded dto.SiteImage
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, uploadResp.Body.Bytes()).Data, &uploaded))
	require.Positive(t, uploaded.ID)
	require.Equal(t, domain.SiteImagePurposeContactQR, uploaded.Purpose)
	require.Equal(t, "image/png", uploaded.ContentType)
	require.Equal(t, 3, uploaded.Width)
	require.Equal(t, 2, uploaded.Height)
	require.EqualValues(t, len(pngData), uploaded.Size)
	require.False(t, uploaded.CreatedAt.IsZero())

	contactPayload := map[string]any{
		"items": []map[string]any{
			{
				"id":          "contact-2",
				"type":        "text",
				"label":       "QQ",
				"value":       "123456",
				"qr_image_id": nil,
				"enabled":     false,
			},
			{
				"id":          "contact-1",
				"type":        "link",
				"label":       "客服",
				"value":       "https://example.com/support",
				"qr_image_id": uploaded.ID,
				"sort_order":  99,
				"enabled":     true,
			},
		},
	}
	contactBody, err := json.Marshal(contactPayload)
	require.NoError(t, err)
	saveContacts := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/contact-entries",
		"application/json",
		contactBody,
	)
	require.Equal(t, http.StatusOK, saveContacts.Code)
	var savedContacts dto.SiteContactEntriesResponse
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, saveContacts.Body.Bytes()).Data, &savedContacts))
	require.Len(t, savedContacts.Items, 2)
	require.Equal(t, 0, savedContacts.Items[0].SortOrder)
	require.Equal(t, 1, savedContacts.Items[1].SortOrder)
	require.NotNil(t, savedContacts.Items[1].QRImageID)
	require.Equal(t, uploaded.ID, *savedContacts.Items[1].QRImageID)

	unknownQR := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/contact-entries",
		"application/json",
		[]byte(`{"items":[{"id":"x","type":"text","label":"x","value":"v","qr_image_id":99999,"enabled":true}]}`),
	)
	require.Equal(t, http.StatusBadRequest, unknownQR.Code)
	require.Equal(t, domain.ErrSiteContactQRImageInvalid.Reason, decodeAdminSiteEnvelope(t, unknownQR.Body.Bytes()).Reason)

	getContacts := adminSiteRequest(t, router, http.MethodGet, "/api/v1/admin/site/contact-entries", "", nil)
	var loadedContacts dto.SiteContactEntriesResponse
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, getContacts.Body.Bytes()).Data, &loadedContacts))
	require.Len(t, loadedContacts.Items, 2)

	duplicateHeader := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/header-links",
		"application/json",
		[]byte(`{"items":[{"id":"a","title":"A","url":"https://docs.example.com","icon":"book","open_in_new_tab":true,"public_visible":true,"enabled":true},{"id":"b","title":"B","url":"HTTPS://DOCS.EXAMPLE.COM","icon":"","open_in_new_tab":false,"public_visible":true,"enabled":true}]}`),
	)
	require.Equal(t, http.StatusBadRequest, duplicateHeader.Code)
	require.Equal(t, domain.ErrSiteHeaderNavLinkURLDuplicate.Reason, decodeAdminSiteEnvelope(t, duplicateHeader.Body.Bytes()).Reason)

	saveHeaders := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/header-links",
		"application/json",
		[]byte(`{"items":[{"id":"docs","title":"文档","url":"https://docs.example.com","icon":"book","open_in_new_tab":true,"public_visible":true,"sort_order":8,"enabled":true},{"id":"status","title":"状态","url":"https://status.example.com","icon":"","open_in_new_tab":false,"public_visible":false,"enabled":false}]}`),
	)
	require.Equal(t, http.StatusOK, saveHeaders.Code)
	var savedHeaders dto.SiteHeaderNavLinksResponse
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, saveHeaders.Body.Bytes()).Data, &savedHeaders))
	require.Len(t, savedHeaders.Items, 2)
	require.Equal(t, "docs", savedHeaders.Items[0].ID)
	require.Equal(t, 0, savedHeaders.Items[0].SortOrder)
	require.Equal(t, 1, savedHeaders.Items[1].SortOrder)

	footerResp := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/footer",
		"application/json",
		[]byte(`{"configured":false,"brand_line":"Sub2API","copyright_line":"© 2026","notice_line":""}`),
	)
	require.Equal(t, http.StatusOK, footerResp.Code)
	var savedFooter dto.SiteFooterConfig
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, footerResp.Body.Bytes()).Data, &savedFooter))
	require.True(t, savedFooter.Configured)
	require.Equal(t, "Sub2API", savedFooter.BrandLine)

	clearFooter := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/footer",
		"application/json",
		[]byte(`{"configured":true,"brand_line":"","copyright_line":"","notice_line":""}`),
	)
	require.Equal(t, http.StatusOK, clearFooter.Code)
	var clearedFooter dto.SiteFooterConfig
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, clearFooter.Body.Bytes()).Data, &clearedFooter))
	require.False(t, clearedFooter.Configured)

	seoImageBody, seoImageContentType := adminSiteMultipartBody(
		t,
		domain.SiteImagePurposeSEOOG,
		true,
		pngData,
		true,
	)
	seoImageResp := adminSiteRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/admin/site/images",
		seoImageContentType,
		seoImageBody.Bytes(),
	)
	require.Equal(t, http.StatusOK, seoImageResp.Code)
	var seoImage dto.SiteImage
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, seoImageResp.Body.Bytes()).Data, &seoImage))

	wrongPurposeSEO := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/seo",
		"application/json",
		[]byte(`{"title":"Title","og_image_id":`+strconv.FormatInt(uploaded.ID, 10)+`}`),
	)
	require.Equal(t, http.StatusBadRequest, wrongPurposeSEO.Code)
	require.Equal(t, domain.ErrSiteSEOImageInvalid.Reason, decodeAdminSiteEnvelope(t, wrongPurposeSEO.Body.Bytes()).Reason)

	saveSEO := adminSiteRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/admin/site/seo",
		"application/json",
		[]byte(`{"title":"SEO Title","description":"Desc","keywords":"k1,k2","og_image_id":`+
			strconv.FormatInt(seoImage.ID, 10)+`,"og_image_url":"https://evil.example.com/image.png"}`),
	)
	require.Equal(t, http.StatusOK, saveSEO.Code)
	var savedSEO dto.SiteSEOConfig
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, saveSEO.Body.Bytes()).Data, &savedSEO))
	require.True(t, savedSEO.Configured)
	require.Equal(t, seoImage.ID, savedSEO.OGImageID)
	require.Equal(t, "/api/v1/site/images/"+strconv.FormatInt(seoImage.ID, 10), savedSEO.OGImageURL)

	getSEO := adminSiteRequest(t, router, http.MethodGet, "/api/v1/admin/site/seo", "", nil)
	require.Equal(t, http.StatusOK, getSEO.Code)
}

func TestAdminSiteImageUploadValidationAndRead(t *testing.T) {
	stack := newAdminSiteTestStack()
	router := newAdminSiteTestRouter(stack)
	pngData := adminSiteTestPNG(t, 2, 2)

	missingPurposeBody, missingPurposeType := adminSiteMultipartBody(t, "", false, pngData, true)
	missingPurpose := adminSiteRequest(
		t, router, http.MethodPost, "/api/v1/admin/site/images", missingPurposeType, missingPurposeBody.Bytes(),
	)
	require.Equal(t, http.StatusBadRequest, missingPurpose.Code)
	require.Equal(t, domain.ErrSiteImagePurposeInvalid.Reason, decodeAdminSiteEnvelope(t, missingPurpose.Body.Bytes()).Reason)

	missingFileBody, missingFileType := adminSiteMultipartBody(t, domain.SiteImagePurposeContactQR, true, nil, false)
	missingFile := adminSiteRequest(
		t, router, http.MethodPost, "/api/v1/admin/site/images", missingFileType, missingFileBody.Bytes(),
	)
	require.Equal(t, http.StatusBadRequest, missingFile.Code)
	require.Equal(t, domain.ErrSiteImageInvalid.Reason, decodeAdminSiteEnvelope(t, missingFile.Body.Bytes()).Reason)

	invalidPurposeBody, invalidPurposeType := adminSiteMultipartBody(t, "avatar", true, pngData, true)
	invalidPurpose := adminSiteRequest(
		t, router, http.MethodPost, "/api/v1/admin/site/images", invalidPurposeType, invalidPurposeBody.Bytes(),
	)
	require.Equal(t, http.StatusBadRequest, invalidPurpose.Code)
	require.Equal(t, domain.ErrSiteImagePurposeInvalid.Reason, decodeAdminSiteEnvelope(t, invalidPurpose.Body.Bytes()).Reason)

	invalidFileBody, invalidFileType := adminSiteMultipartBody(
		t, domain.SiteImagePurposeContactQR, true, []byte("not an image"), true,
	)
	invalidFile := adminSiteRequest(
		t, router, http.MethodPost, "/api/v1/admin/site/images", invalidFileType, invalidFileBody.Bytes(),
	)
	require.Equal(t, http.StatusBadRequest, invalidFile.Code)
	require.Equal(t, domain.ErrSiteImageInvalid.Reason, decodeAdminSiteEnvelope(t, invalidFile.Body.Bytes()).Reason)

	nonMultipart := adminSiteRequest(
		t, router, http.MethodPost, "/api/v1/admin/site/images", "application/json", []byte(`{"file":"x"}`),
	)
	require.Equal(t, http.StatusBadRequest, nonMultipart.Code)
	require.Equal(t, domain.ErrSiteImageInvalid.Reason, decodeAdminSiteEnvelope(t, nonMultipart.Body.Bytes()).Reason)

	oversizeBody, oversizeType := adminSiteMultipartBody(
		t,
		domain.SiteImagePurposeContactQR,
		true,
		bytes.Repeat([]byte{'x'}, domain.AnnouncementImageUploadBodyLimit+1024),
		true,
	)
	oversize := adminSiteRequest(
		t, router, http.MethodPost, "/api/v1/admin/site/images", oversizeType, oversizeBody.Bytes(),
	)
	require.Equal(t, http.StatusRequestEntityTooLarge, oversize.Code)
	require.Equal(t, domain.ErrSiteImageRequestTooLarge.Reason, decodeAdminSiteEnvelope(t, oversize.Body.Bytes()).Reason)

	validBody, validType := adminSiteMultipartBody(t, domain.SiteImagePurposeContactQR, true, pngData, true)
	validResp := adminSiteRequest(
		t, router, http.MethodPost, "/api/v1/admin/site/images", validType, validBody.Bytes(),
	)
	require.Equal(t, http.StatusOK, validResp.Code)
	var uploaded dto.SiteImage
	require.NoError(t, json.Unmarshal(decodeAdminSiteEnvelope(t, validResp.Body.Bytes()).Data, &uploaded))

	imagePath := "/api/v1/admin/site/images/" + strconv.FormatInt(uploaded.ID, 10)
	imageResp := adminSiteRequest(t, router, http.MethodGet, imagePath, "", nil)
	require.Equal(t, http.StatusOK, imageResp.Code)
	require.Equal(t, "private, no-store", imageResp.Header().Get("Cache-Control"))
	require.Equal(t, "nosniff", imageResp.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "image/png", imageResp.Header().Get("Content-Type"))
	require.Equal(t, pngData, imageResp.Body.Bytes())

	for _, path := range []string{"/api/v1/admin/site/images/abc", "/api/v1/admin/site/images/999999"} {
		recorder := adminSiteRequest(t, router, http.MethodGet, path, "", nil)
		require.Equal(t, http.StatusNotFound, recorder.Code)
		require.Equal(t, domain.ErrSiteImageNotFound.Reason, decodeAdminSiteEnvelope(t, recorder.Body.Bytes()).Reason)
		require.Equal(t, "private, no-store", recorder.Header().Get("Cache-Control"))
	}
}
