// Package export writes pages into files that people read outside the application.
package export

import "grindstone/internal/biz"

// words are what the files say besides the page itself.
type words struct {
	// unavailable stands for whatever the reader may not know, without telling what it is.
	unavailable          string
	image, video, file   string
	tooLarge, unreadable string
	diagram              string
	row, column          string
	callouts             map[string]string
	missingGlyphs        string
}

var languages = map[biz.Language]words{
	biz.English: {
		unavailable: "(not available)",
		image:       "Image", video: "Video", file: "File",
		tooLarge: "too large for this file", unreadable: "cannot be shown here",
		diagram: "Diagram, shown as its source",
		row:     "Row", column: "column",
		callouts:      map[string]string{"info": "Info", "success": "Success", "warning": "Warning", "danger": "Danger"},
		missingGlyphs: "The fonts of this file lack some characters. Each stands here as its Unicode code, such as [U+4E2D]. The Markdown export has them as written.",
	},
	biz.Indonesian: {
		unavailable: "(tidak tersedia)",
		image:       "Gambar", video: "Video", file: "Berkas",
		tooLarge: "terlalu besar untuk berkas ini", unreadable: "tidak dapat ditampilkan di sini",
		diagram: "Diagram, ditampilkan sebagai kode sumbernya",
		row:     "Baris", column: "kolom",
		callouts:      map[string]string{"info": "Info", "success": "Berhasil", "warning": "Peringatan", "danger": "Bahaya"},
		missingGlyphs: "Fon berkas ini tidak memiliki beberapa karakter. Masing-masing ditulis sebagai kode Unicode, misalnya [U+4E2D]. Ekspor Markdown memuatnya seperti aslinya.",
	},
}

func (w words) media(node string) string {
	switch node {
	case "image":
		return w.image
	case "video":
		return w.video
	default:
		return w.file
	}
}
