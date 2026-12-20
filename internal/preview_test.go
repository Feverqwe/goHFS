package internal

import (
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestPreviewOfNarrowImage(t *testing.T) {
	for _, test := range []struct {
		name string
		size image.Point
		want image.Point
	}{
		{"portrait", image.Pt(1, 600), image.Pt(1, 300)},
		{"landscape", image.Pt(600, 1), image.Pt(300, 1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "source.jpg")
			preview := filepath.Join(dir, "preview.jpg")
			file, err := os.Create(source)
			if err != nil {
				t.Fatal(err)
			}
			encodeErr := jpeg.Encode(file, image.NewRGBA(image.Rectangle{Max: test.size}), nil)
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			if err := (&PreviewManager{}).generateImagePreview(source, preview); err != nil {
				t.Fatal(err)
			}
			file, err = os.Open(preview)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			decoded, err := jpeg.Decode(file)
			if err != nil {
				t.Fatal(err)
			}
			if got := decoded.Bounds().Size(); got != test.want {
				t.Errorf("preview size = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPreviewPublishesOnlyAfterGeneratorSucceeds(t *testing.T) {
	m := &PreviewManager{cacheDir: t.TempDir()}
	task := PreviewTask{PreviewID: "version.jpg"}
	finalPath := m.GetPreviewPath(task.PreviewID)
	failure := errors.New("generation interrupted")
	generate := func(result error) func(string, string) error {
		return func(_ string, output string) error {
			if err := os.WriteFile(output, []byte("generated"), 0600); err != nil {
				return err
			}
			if _, err := os.Stat(finalPath); !os.IsNotExist(err) {
				t.Errorf("preview became visible while the generator was running: %v", err)
			}
			return result
		}
	}
	if err := m.publishPreview(task, generate(failure)); !errors.Is(err, failure) {
		t.Fatalf("generation error = %v, want %v", err, failure)
	}
	if files, err := os.ReadDir(m.cacheDir); err != nil || len(files) != 0 {
		t.Fatalf("failed generation left files behind: %v, %v", files, err)
	}
	if err := m.publishPreview(task, generate(nil)); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(finalPath); err != nil || string(data) != "generated" {
		t.Fatalf("published preview = %q, %v", data, err)
	}
}
