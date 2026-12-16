package service

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestSiteImageServiceUploadValidatesAndStores(t *testing.T) {
	ctx := context.Background()
	stack := newSiteTestStack(nil)
	fixedNow := time.Date(2026, 12, 16, 8, 30, 0, 0, time.UTC)
	stack.imageSvc.now = func() time.Time { return fixedNow }

	pngData := siteTestPNG(t, 3, 2)
	uploaded, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.NoError(t, err)
	require.Equal(t, "image/png", uploaded.ContentType)
	require.Equal(t, 3, uploaded.Width)
	require.Equal(t, 2, uploaded.Height)
	require.EqualValues(t, len(pngData), uploaded.Size)
	require.Equal(t, domain.SiteImagePurposeContactQR, uploaded.Purpose)
	require.Contains(t, uploaded.ObjectKey, "site-images/2026/12/16/")
	require.True(t, strings.HasSuffix(uploaded.ObjectKey, ".png"))
	require.Equal(t, pngData, stack.storage.objects[uploaded.ObjectKey])
	require.Equal(t, "image/png", stack.storage.contentTypes[uploaded.ObjectKey])

	jpegData := siteTestJPEG(t, 4, 3)
	jpegImage, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeSEOOG, jpegData)
	require.NoError(t, err)
	require.Equal(t, "image/jpeg", jpegImage.ContentType)
	require.Equal(t, domain.SiteImagePurposeSEOOG, jpegImage.Purpose)
	require.True(t, strings.HasSuffix(jpegImage.ObjectKey, ".jpg"))

	_, err = stack.imageSvc.UploadImage(ctx, "avatar", pngData)
	require.ErrorIs(t, err, domain.ErrSiteImagePurposeInvalid)

	for name, data := range map[string][]byte{
		"empty":      {},
		"plain-text": []byte("not an image"),
		"oversized":  bytes.Repeat([]byte{'x'}, domain.AnnouncementImageMaxBytes+1),
		"too-many-pixels": siteTestPNGWithDimensions(
			t,
			pngData,
			40_001,
			1_000,
		),
	} {
		t.Run(name, func(t *testing.T) {
			_, uploadErr := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, data)
			require.ErrorIs(t, uploadErr, domain.ErrSiteImageInvalid)
		})
	}

	countBefore := stack.imageRepo.count()
	stack.imageSvc.SetObjectStorage(nil)
	_, err = stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.ErrorIs(t, err, domain.ErrSiteImageStorageUnavailable)
	stack.imageSvc.SetObjectStorage(stack.storage)

	stack.storage.putErr = domain.ErrTicketStorageUnavailable
	_, err = stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.ErrorIs(t, err, domain.ErrSiteImageStorageUnavailable)
	require.Equal(t, countBefore, stack.imageRepo.count())

	stack.storage.putErr = errors.New("storage write failed")
	_, err = stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.Error(t, err)
	require.Equal(t, countBefore, stack.imageRepo.count())

	stack.storage.putErr = errors.New("storage write failed")
	stack.storage.deleteErr = errors.New("storage delete failed")
	_, err = stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.Error(t, err)
	require.Equal(t, countBefore+1, stack.imageRepo.count())

	stack.storage.putErr = nil
	stack.storage.deleteErr = nil
	require.NoError(t, stack.imageSvc.CleanupImagesAt(ctx, fixedNow.Add(2*time.Hour)))
	require.Zero(t, stack.imageRepo.count())
	require.Empty(t, stack.storage.objects)
}

func TestSiteImageServiceReadAuthorization(t *testing.T) {
	ctx := context.Background()
	stack := newSiteTestStack(nil)
	pngData := siteTestPNG(t, 2, 2)

	contactEnabled, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.NoError(t, err)
	contactDisabled, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.NoError(t, err)
	seoReferenced, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeSEOOG, pngData)
	require.NoError(t, err)
	seoOrphan, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeSEOOG, pngData)
	require.NoError(t, err)
	orphan, err := stack.imageSvc.UploadImage(ctx, domain.SiteImagePurposeContactQR, pngData)
	require.NoError(t, err)

	enabledID := contactEnabled.ID
	disabledID := contactDisabled.ID
	_, err = stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "enabled", Type: "text", Label: "客服", Value: "v", QRImageID: &enabledID, Enabled: true},
		{ID: "disabled", Type: "text", Label: "停用", Value: "v", QRImageID: &disabledID, Enabled: false},
	})
	require.NoError(t, err)
	_, err = stack.customization.SaveSEO(ctx, domain.SiteSEOConfig{OGImageID: seoReferenced.ID})
	require.NoError(t, err)

	content, err := stack.imageSvc.GetPublicImage(ctx, contactEnabled.ID)
	require.NoError(t, err)
	require.Equal(t, pngData, content.Data)
	require.Equal(t, "image/png", content.ContentType)

	content, err = stack.imageSvc.GetPublicImage(ctx, seoReferenced.ID)
	require.NoError(t, err)
	require.Equal(t, pngData, content.Data)

	for _, deniedID := range []int64{contactDisabled.ID, seoOrphan.ID, orphan.ID, 0, 999_999} {
		_, err = stack.imageSvc.GetPublicImage(ctx, deniedID)
		require.ErrorIs(t, err, domain.ErrSiteImageNotFound)
	}

	adminContent, err := stack.imageSvc.GetAdminImage(ctx, orphan.ID)
	require.NoError(t, err)
	require.Equal(t, pngData, adminContent.Data)
	_, err = stack.imageSvc.GetAdminImage(ctx, 999_999)
	require.ErrorIs(t, err, domain.ErrSiteImageNotFound)

	// 停用已启用项后，原公开引用立即失效。
	_, err = stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "enabled", Type: "text", Label: "客服", Value: "v", QRImageID: &enabledID, Enabled: false},
	})
	require.NoError(t, err)
	_, err = stack.imageSvc.GetPublicImage(ctx, contactEnabled.ID)
	require.ErrorIs(t, err, domain.ErrSiteImageNotFound)

	// 恢复引用后验证对象缺失与存储不可用。
	_, err = stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "enabled", Type: "text", Label: "客服", Value: "v", QRImageID: &enabledID, Enabled: true},
	})
	require.NoError(t, err)
	require.NoError(t, stack.storage.Delete(ctx, contactEnabled.ObjectKey))
	_, err = stack.imageSvc.GetPublicImage(ctx, contactEnabled.ID)
	require.ErrorIs(t, err, domain.ErrSiteImageNotFound)

	stack.storage.getErr = domain.ErrTicketStorageUnavailable
	_, err = stack.imageSvc.GetPublicImage(ctx, contactEnabled.ID)
	require.ErrorIs(t, err, domain.ErrSiteImageStorageUnavailable)
	stack.storage.getErr = nil

	// 图片用途与配置引用不匹配时不允许公开读取。
	stack.settingsRepo.setValue(
		"site_contact_entries",
		`[{"id":"bad","type":"text","label":"bad","value":"v","qr_image_id":`+
			strconv.FormatInt(seoOrphan.ID, 10)+`,"sort_order":0,"enabled":true}]`,
	)
	_, err = stack.imageSvc.GetPublicImage(ctx, seoOrphan.ID)
	require.ErrorIs(t, err, domain.ErrSiteImageNotFound)
}

func TestSiteImageServiceCleanupRespectsGraceAndReferences(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	stack := newSiteTestStack(nil)
	stack.imageSvc.now = func() time.Time { return now }

	oldImages := make([]domain.SiteImage, 0, 105)
	for i := 0; i < 105; i++ {
		image := stack.imageRepo.seed(domain.SiteImage{
			Purpose:   domain.SiteImagePurposeContactQR,
			CreatedAt: now.Add(-2 * time.Hour),
		})
		stack.storage.putDirect(image.ObjectKey, []byte("data"), image.ContentType)
		oldImages = append(oldImages, image)
	}
	fresh := stack.imageRepo.seed(domain.SiteImage{CreatedAt: now.Add(-30 * time.Minute)})
	boundary := stack.imageRepo.seed(domain.SiteImage{CreatedAt: now.Add(-domain.SiteImageCleanupGrace)})
	referencedEnabled := stack.imageRepo.seed(domain.SiteImage{
		Purpose:   domain.SiteImagePurposeContactQR,
		CreatedAt: now.Add(-3 * time.Hour),
	})
	referencedDisabled := stack.imageRepo.seed(domain.SiteImage{
		Purpose:   domain.SiteImagePurposeContactQR,
		CreatedAt: now.Add(-3 * time.Hour),
	})
	referencedSEO := stack.imageRepo.seed(domain.SiteImage{
		Purpose:   domain.SiteImagePurposeSEOOG,
		CreatedAt: now.Add(-3 * time.Hour),
	})
	kept := []domain.SiteImage{fresh, boundary, referencedEnabled, referencedDisabled, referencedSEO}
	for _, image := range kept {
		stack.storage.putDirect(image.ObjectKey, []byte("data"), image.ContentType)
	}
	enabledID := referencedEnabled.ID
	disabledID := referencedDisabled.ID
	_, err := stack.customization.SaveContactEntries(ctx, []domain.SiteContactEntry{
		{ID: "enabled", Type: "text", Label: "启用", Value: "v", QRImageID: &enabledID, Enabled: true},
		{ID: "disabled", Type: "text", Label: "停用", Value: "v", QRImageID: &disabledID, Enabled: false},
	})
	require.NoError(t, err)
	_, err = stack.customization.SaveSEO(ctx, domain.SiteSEOConfig{OGImageID: referencedSEO.ID})
	require.NoError(t, err)

	require.NoError(t, stack.imageSvc.CleanupImagesAt(ctx, now))
	for _, image := range oldImages {
		require.False(t, stack.imageRepo.contains(image.ID))
		require.False(t, stack.storage.has(image.ObjectKey))
	}
	for _, image := range kept {
		require.True(t, stack.imageRepo.contains(image.ID))
		require.True(t, stack.storage.has(image.ObjectKey))
	}
	require.GreaterOrEqual(t, stack.imageRepo.listCalls, 2)

	failed := stack.imageRepo.seed(domain.SiteImage{CreatedAt: now.Add(-2 * time.Hour)})
	stack.storage.putDirect(failed.ObjectKey, []byte("data"), failed.ContentType)
	stack.storage.deleteErr = errors.New("delete failed")
	err = stack.imageSvc.CleanupImagesAt(ctx, now)
	require.Error(t, err)
	require.True(t, stack.imageRepo.contains(failed.ID))
	require.True(t, stack.storage.has(failed.ObjectKey))
	stack.storage.deleteErr = nil
	require.NoError(t, stack.imageSvc.CleanupImagesAt(ctx, now))
	require.False(t, stack.imageRepo.contains(failed.ID))
	require.False(t, stack.storage.has(failed.ObjectKey))

	missingObject := stack.imageRepo.seed(domain.SiteImage{CreatedAt: now.Add(-2 * time.Hour)})
	require.NoError(t, stack.imageSvc.CleanupImagesAt(ctx, now))
	require.False(t, stack.imageRepo.contains(missingObject.ID))

	remaining := stack.imageRepo.seed(domain.SiteImage{CreatedAt: now.Add(-2 * time.Hour)})
	stack.storage.putDirect(remaining.ObjectKey, []byte("data"), remaining.ContentType)
	stack.settingsRepo.getErr = errors.New("database unavailable")
	err = stack.imageSvc.CleanupImagesAt(ctx, now)
	require.Error(t, err)
	require.True(t, stack.imageRepo.contains(remaining.ID))
	require.True(t, stack.storage.has(remaining.ObjectKey))
}

func TestSiteImageCleanupSchedulerRunsAndStops(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	stack := newSiteTestStack(nil)
	stack.imageSvc.now = func() time.Time { return now }

	expired := stack.imageRepo.seed(domain.SiteImage{CreatedAt: now.Add(-2 * time.Hour)})
	fresh := stack.imageRepo.seed(domain.SiteImage{CreatedAt: now.Add(-30 * time.Minute)})
	stack.storage.putDirect(expired.ObjectKey, []byte("data"), expired.ContentType)
	stack.storage.putDirect(fresh.ObjectKey, []byte("data"), fresh.ContentType)

	scheduler := NewSiteImageCleanupScheduler(stack.imageSvc)
	stop := scheduler.Start(ctx)
	require.Eventually(t, func() bool {
		return !stack.imageRepo.contains(expired.ID)
	}, 2*time.Second, 10*time.Millisecond)
	stop()
	require.True(t, stack.imageRepo.contains(fresh.ID))
	require.True(t, stack.storage.has(fresh.ObjectKey))
}
