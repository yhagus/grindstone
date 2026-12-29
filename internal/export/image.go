package export

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	_ "image/gif" // Reads the first picture of an animation.
	"image/jpeg"
	"image/png"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // Attachments can have this type.

	"grindstone/internal/biz"
)

// picture is an image that is part of the document.
type picture struct {
	// name is empty for one that cannot be shown, for the reason.
	name, reason string
	// width and height are in pixels of the original.
	width, height int
}

const (
	// maxPictureSide has 200 pixels per inch at the width of the text.
	maxPictureSide = 1400
	// millimetersPerPixel is the size of a pixel in a browser.
	millimetersPerPixel = 25.4 / 96
)

// shownImage returns the picture with the words of its author below. One that cannot be shown is named.
func (d *drawing) shownImage(n biz.PageNode, in room) []piece {
	ref := d.Reference(n)
	if !ref.Available {
		return d.text(d.named(n, ""), bodySize, in)
	}
	p, known := d.pictures[ref.ID]
	if !known {
		p = d.picture(ref)
		d.pictures[ref.ID] = p
	}
	if p.name == "" {
		return d.text(d.named(n, p.reason), bodySize, in)
	}
	var caption []piece
	if alt := alternative(n); alt != "" {
		caption = d.lines(d.shown(alt, style{face: face{sans, "I"}, size: codeSize, color: faint}), codeSize, in, false)
	}
	width := float64(number(n, "width", p.width)) * millimetersPerPixel
	width = min(width, in.width)
	height := width * float64(p.height) / float64(p.width)
	if height > in.height {
		width, height = width*in.height/height, in.height
	}
	shown := piece{height: height, leads: len(caption) > 0, draw: func(x, y float64) {
		d.pdf.ImageOptions(p.name, x+in.align.offset(in.width-width), y, width, height, false, fpdf.ImageOptions{}, 0, "")
	}}
	return append([]piece{shown}, caption...)
}

// picture reads an attachment into the document.
func (d *drawing) picture(ref biz.ResolvedPageReference) picture {
	body, err := d.Image(d.ctx, ref)
	if errors.Is(err, biz.ErrPageImageTooLarge) {
		return picture{reason: d.tooLarge}
	}
	if err != nil {
		return picture{reason: d.unreadable}
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil || config.Width < 1 || config.Height < 1 {
		return picture{reason: d.unreadable}
	}
	if int64(config.Width)*int64(config.Height) > d.maxPixels {
		return picture{reason: d.tooLarge}
	}
	decoded, format, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return picture{reason: d.unreadable}
	}
	// Encoding it again leaves out what else the file holds, such as the place where a photo was taken.
	drawn := upright(reduced(decoded), orientation(body))
	kind := "png"
	var encoded bytes.Buffer
	if format == "jpeg" {
		kind = "jpg"
		err = jpeg.Encode(&encoded, drawn, &jpeg.Options{Quality: 85})
	} else {
		err = png.Encode(&encoded, drawn)
	}
	if err != nil {
		return picture{reason: d.unreadable}
	}
	if d.pdf.RegisterImageOptionsReader(ref.ID, fpdf.ImageOptions{ImageType: kind}, &encoded); d.pdf.Err() {
		d.pdf.ClearError()
		return picture{reason: d.unreadable}
	}
	size := drawn.Bounds().Size()
	// The original size decides how large it is on the page.
	scale := float64(max(config.Width, config.Height)) / float64(max(size.X, size.Y))
	return picture{name: ref.ID, width: max(int(float64(size.X)*scale), 1), height: max(int(float64(size.Y)*scale), 1)}
}

// reduced returns an image on white, no larger than the paper can show.
func reduced(from image.Image) *image.RGBA {
	size := from.Bounds().Size()
	if longest := max(size.X, size.Y); longest > maxPictureSide {
		size = image.Pt(max(size.X*maxPictureSide/longest, 1), max(size.Y*maxPictureSide/longest, 1))
	}
	to := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(to, to.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.BiLinear.Scale(to, to.Bounds(), from, from.Bounds(), draw.Over, nil)
	return to
}

// upright turns an image as a camera noted it, from 1 to 8 as Exif counts them.
func upright(from *image.RGBA, orientation int) *image.RGBA {
	w, h := from.Bounds().Dx(), from.Bounds().Dy()
	var source func(x, y int) (int, int)
	turned := false
	switch orientation {
	case 2:
		source = func(x, y int) (int, int) { return w - 1 - x, y }
	case 3:
		source = func(x, y int) (int, int) { return w - 1 - x, h - 1 - y }
	case 4:
		source = func(x, y int) (int, int) { return x, h - 1 - y }
	case 5:
		source, turned = func(x, y int) (int, int) { return y, x }, true
	case 6:
		source, turned = func(x, y int) (int, int) { return y, h - 1 - x }, true
	case 7:
		source, turned = func(x, y int) (int, int) { return w - 1 - y, h - 1 - x }, true
	case 8:
		source, turned = func(x, y int) (int, int) { return w - 1 - y, x }, true
	default:
		return from
	}
	size := image.Pt(w, h)
	if turned {
		size = image.Pt(h, w)
	}
	to := image.NewRGBA(image.Rectangle{Max: size})
	for y := range size.Y {
		for x := range size.X {
			to.SetRGBA(x, y, from.RGBAAt(source(x, y)))
		}
	}
	return to
}

// orientation returns what the Exif data of a JPEG file says about its orientation, 1 when it says nothing.
func orientation(file []byte) int {
	const upright, tag = 1, 0x0112
	if !bytes.HasPrefix(file, []byte{0xFF, 0xD8}) {
		return upright
	}
	// The segments before the picture itself: a marker, then a length that includes itself.
	for rest := file[2:]; len(rest) >= 4 && rest[0] == 0xFF && rest[1] != 0xDA; {
		length := int(binary.BigEndian.Uint16(rest[2:]))
		if length < 2 || len(rest) < 2+length {
			return upright
		}
		segment, isExif := bytes.CutPrefix(rest[4:2+length], []byte("Exif\x00\x00"))
		if rest[1] != 0xE1 || !isExif {
			rest = rest[2+length:]
			continue
		}
		var order binary.ByteOrder = binary.BigEndian
		if bytes.HasPrefix(segment, []byte("II")) {
			order = binary.LittleEndian
		}
		if len(segment) < 8 {
			return upright
		}
		start := uint64(order.Uint32(segment[4:]))
		if start+2 > uint64(len(segment)) {
			return upright
		}
		entries := segment[start+2:]
		for range order.Uint16(segment[start:]) {
			if len(entries) < 12 {
				return upright
			}
			if order.Uint16(entries) == tag {
				return int(order.Uint16(entries[8:]))
			}
			entries = entries[12:]
		}
		return upright
	}
	return upright
}
