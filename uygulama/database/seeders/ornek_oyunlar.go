package seeders

import (
	"archive/zip"
	"bytes"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"path"

	"app/models"
	"app/services"
)

// Her oyun klasöründe index.html, oyun.js ve kapak.jpg var; ortak/ bütün paketlere eklenir.
//
//go:embed oyunlar
var demoGameFiles embed.FS

// Ana sayfadaki ada sahnesinden alınmış fotoğraflar ve örnek logolar.
//
//go:embed gorseller
var demoImageFiles embed.FS

func demoGameZip(name string) ([]byte, error) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, dir := range []string{"oyunlar/" + name, "oyunlar/ortak"} {
		entries, err := fs.ReadDir(demoGameFiles, dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.Name() == "kapak.jpg" {
				continue
			}
			data, err := demoGameFiles.ReadFile(path.Join(dir, entry.Name()))
			if err != nil {
				return nil, err
			}
			w, err := archive.Create(entry.Name())
			if err != nil {
				return nil, err
			}
			if _, err := w.Write(data); err != nil {
				return nil, err
			}
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func uploadDemoGame(ctx context.Context, svc *services.Services, slug string, teamID int64, name string) error {
	cover, err := demoGameFiles.ReadFile("oyunlar/" + name + "/kapak.jpg")
	if err != nil {
		return err
	}
	bundle, err := demoGameZip(name)
	if err != nil {
		return err
	}
	for _, asset := range []struct {
		kind, filename, mime string
		data                 []byte
	}{
		{models.GameAssetCover, name + ".jpg", "image/jpeg", cover},
		{models.GameAssetHTML5, name + ".zip", "application/zip", bundle},
	} {
		up, cleanup, err := makeUpload(asset.filename, asset.mime, asset.data)
		if err != nil {
			return err
		}
		_, err = svc.Jam.UploadGameAsset(ctx, slug, teamID, asset.kind, up, services.IstekBilgisi{})
		cleanup()
		if err != nil {
			return fmt.Errorf("%s: %w", asset.filename, err)
		}
	}
	return nil
}
