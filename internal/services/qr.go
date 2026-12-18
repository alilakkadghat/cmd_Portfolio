package services

import (
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// RenderTerminalQR renders a compact, scannable QR code using Unicode half-block characters.
// Because each terminal cell is roughly 2:1 tall, packing two vertical QR rows into one text row
// produces a crisp square QR code that scans reliably off any terminal screen.
func RenderTerminalQR(content string) (string, error) {
	qr, err := qrcode.New(content, qrcode.Low)
	if err != nil {
		return "", err
	}
	qr.DisableBorder = false
	bitmap := qr.Bitmap()
	rows := len(bitmap)
	if rows == 0 {
		return "", nil
	}
	cols := len(bitmap[0])

	var b strings.Builder
	// Invert modules for dark terminal backgrounds: light modules use foreground color, dark use background.
	for y := 0; y < rows; y += 2 {
		for x := 0; x < cols; x++ {
			topDark := bitmap[y][x]
			bottomDark := false
			if y+1 < rows {
				bottomDark = bitmap[y+1][x]
			}
			// Render light modules as filled blocks so dark terminals have a clean white quiet zone.
			topLight := !topDark
			bottomLight := !bottomDark
			switch {
			case topLight && bottomLight:
				b.WriteRune('█')
			case topLight && !bottomLight:
				b.WriteRune('▀')
			case !topLight && bottomLight:
				b.WriteRune('▄')
			default:
				b.WriteRune(' ')
			}
		}
		if y+2 < rows {
			b.WriteRune('\n')
		}
	}
	return b.String(), nil
}
