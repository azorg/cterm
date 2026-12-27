// File: "graphics.go"

package vt

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"
	"strings"
)

/*
Терминальная графика (SPEC IMG): sixel, kitty graphics, iTerm2 inline images.

Все три протокола приходят в общем потоке pty escape-последовательностями:
iTerm2 - OSC 1337;File=..., sixel - DCS ... q, kitty - APC G. Парсер копит
строку до ST/BEL и передаёт сюда; модель декодирует изображение в RGBA
(с лимитами), хранит его в ограниченном кэше и список размещений на каждом
экране. Виджет забирает видимые размещения (VisibleImages) и рисует их в
кадре; в историю прокрутки изображения не попадают (v1).
*/

// GraphicsProtocol - протокол терминальной графики.
type GraphicsProtocol uint8

// Протоколы изображений.
const (
	// GraphicsNone - нет протокола (нулевое значение).
	GraphicsNone GraphicsProtocol = iota
	// GraphicsSixel - sixel (DEC DCS ... q).
	GraphicsSixel
	// GraphicsKitty - kitty graphics (APC G).
	GraphicsKitty
	// GraphicsITerm2 - iTerm2 inline images (OSC 1337;File=...).
	GraphicsITerm2
)

// GraphicsMask - включённые протоколы (политика terminal.graphics).
type GraphicsMask uint8

// Маска протоколов.
const (
	// GraphicsOff - графика выключена.
	GraphicsOff GraphicsMask = 0
	// GraphicsSixelMask - разрешён sixel.
	GraphicsSixelMask GraphicsMask = 1 << iota
	// GraphicsKittyMask - разрешён kitty graphics.
	GraphicsKittyMask
	// GraphicsITerm2Mask - разрешены iTerm2 inline images.
	GraphicsITerm2Mask
	// GraphicsAll - разрешены все поддерживаемые протоколы.
	GraphicsAll = GraphicsSixelMask | GraphicsKittyMask | GraphicsITerm2Mask
)

// String возвращает имя протокола (для журнала и тестов).
func (p GraphicsProtocol) String() string {
	switch p {
	case GraphicsSixel:
		return "sixel"
	case GraphicsKitty:
		return "kitty"
	case GraphicsITerm2:
		return "iterm2"
	}
	return "none"
}

// ParseGraphicsMask разбирает значение terminal.graphics:
// "off" | "all" | "sixel" | "kitty" | "iterm2" | список через запятую.
// Пустая строка - "all" (умолчание). Неизвестное значение - false.
func ParseGraphicsMask(s string) (GraphicsMask, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || s == "all" || s == "on" {
		return GraphicsAll, true
	}
	if s == "off" || s == "none" {
		return GraphicsOff, true
	}
	var m GraphicsMask
	for _, part := range strings.Split(s, ",") {
		switch strings.TrimSpace(part) {
		case "sixel":
			m |= GraphicsSixelMask
		case "kitty":
			m |= GraphicsKittyMask
		case "iterm2":
			m |= GraphicsITerm2Mask
		case "":
			// пустой элемент списка игнорируем
		default:
			return GraphicsOff, false
		}
	}
	return m, true
}

// MaskString возвращает нормализованную запись маски (all/off/список).
func MaskString(m GraphicsMask) string {
	if m == GraphicsAll {
		return "all"
	}
	if m == GraphicsOff {
		return "off"
	}
	var parts []string
	if m&GraphicsSixelMask != 0 {
		parts = append(parts, "sixel")
	}
	if m&GraphicsKittyMask != 0 {
		parts = append(parts, "kitty")
	}
	if m&GraphicsITerm2Mask != 0 {
		parts = append(parts, "iterm2")
	}
	return strings.Join(parts, ",")
}

// GraphicPlacement - видимое размещение изображения (снимок для отрисовки).
type GraphicPlacement struct {
	// ID - идентификатор изображения (kitty i=; для остальных - внутренний).
	ID uint32
	// Protocol - протокол, которым изображение получено.
	Protocol GraphicsProtocol
	// Revision растёт при каждом новом изображении (смена данных).
	Revision uint64
	// ImageWidth, ImageHeight - размеры изображения в пикселях.
	ImageWidth, ImageHeight int
	// Pix - пиксели RGBA (premultiplied), только чтение.
	Pix []byte
	// Col, Row - левый верхний угол размещения в клетках экрана.
	Col, Row int
	// Cols, Rows - размер размещения в клетках (дробный для px/%).
	Cols, Rows float64
	// OffsetX, OffsetY - смещение внутри клетки в долях клетки (kitty X/Y).
	OffsetX, OffsetY float64
	// SrcX, SrcY, SrcW, SrcH - исходный прямоугольник изображения.
	SrcX, SrcY, SrcW, SrcH int
	// Z - порядок наложения (меньше - раньше, ниже).
	Z int
}

// graphicImage - хранимое изображение.
type graphicImage struct {
	id       uint32
	protocol GraphicsProtocol
	w, h     int
	pix      []byte
	rev      uint64
}

// graphicPlacement - размещение на экране.
type graphicPlacement struct {
	pid      uint32
	imageID  uint32
	protocol GraphicsProtocol
	col, row int
	cols     float64
	rows     float64
	offX     float64 // доли клетки
	offY     float64
	srcX     int
	srcY     int
	srcW     int
	srcH     int
	z        int
}

// kittyPending - незавершённая многокадровая (m=1) передача kitty.
type kittyPending struct {
	active  bool
	control string
	payload string
}

// SetGraphics задаёт политику терминальной графики (SPEC IMG).
func (t *Terminal) SetGraphics(mask GraphicsMask) {
	t.mu.Lock()
	t.graphicsMask = mask
	if mask == GraphicsOff {
		t.clearGraphicsLocked()
	}
	t.mu.Unlock()
}

// Graphics возвращает текущую политику терминальной графики.
func (t *Terminal) Graphics() GraphicsMask {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.graphicsMask
}

// SetCellSize сообщает метрики клетки в пикселях (для авторазмеров
// kitty/iTerm2). Вызывается виджетом при смене шрифта/масштаба; значения
// <= 0 возвращают умолчание.
func (t *Terminal) SetCellSize(w, h int) {
	if w <= 0 {
		w = defaultCellW
	}
	if h <= 0 {
		h = defaultCellH
	}
	t.mu.Lock()
	t.cellW, t.cellH = w, h
	t.mu.Unlock()
}

// VisibleImages отдаёт видимые размещения изображений для отрисовки.
// off - прокрутка в историю (как у VisibleCells). Пиксели Pix не
// копируются и доступны только для чтения; dst переиспользуется.
func (t *Terminal) VisibleImages(off int, dst []GraphicPlacement) []GraphicPlacement {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.cur
	dst = dst[:0]
	for i := range s.images {
		pl := &s.images[i]
		img := t.images[pl.imageID]
		if img == nil {
			continue
		}
		row := pl.row + off
		if row >= s.rows || row+int(math.Ceil(pl.rows)) <= 0 {
			continue
		}
		if pl.col >= s.cols || pl.col+int(math.Ceil(pl.cols)) <= 0 {
			continue
		}
		gp := GraphicPlacement{
			ID: img.id, Protocol: pl.protocol, Revision: img.rev,
			ImageWidth: img.w, ImageHeight: img.h, Pix: img.pix,
			Col: pl.col, Row: row, Cols: pl.cols, Rows: pl.rows,
			OffsetX: pl.offX, OffsetY: pl.offY,
			SrcX: pl.srcX, SrcY: pl.srcY, SrcW: pl.srcW, SrcH: pl.srcH,
			Z: pl.z,
		}
		if gp.SrcW <= 0 {
			gp.SrcW = img.w - gp.SrcX
		}
		if gp.SrcH <= 0 {
			gp.SrcH = img.h - gp.SrcY
		}
		dst = append(dst, gp)
	}
	return dst
}

// clearGraphicsLocked очищает кэш изображений и размещения (под t.mu).
func (t *Terminal) clearGraphicsLocked() {
	t.images = nil
	t.imageOrder = nil
	t.imageBytes = 0
	t.kitty = kittyPending{}
	if t.main != nil {
		t.main.clearImages()
	}
	if t.alt != nil {
		t.alt.clearImages()
	}
}

// clearImages очищает изображения экрана (ED 2/3, RIS, alternate screen).
func (s *screen) clearImages() {
	s.images = s.images[:0]
}

// cellMetrics возвращает метрики клетки (под t.mu).
func (t *Terminal) cellMetrics() (float64, float64) {
	w, h := t.cellW, t.cellH
	if w <= 0 {
		w = defaultCellW
	}
	if h <= 0 {
		h = defaultCellH
	}
	return float64(w), float64(h)
}

// storeGraphicLocked кладёт изображение в кэш с вытеснением старых.
// Возвращает id изображения (0 - отказ).
func (t *Terminal) storeGraphicLocked(id uint32, protocol GraphicsProtocol,
	w, h int, pix []byte) uint32 {
	if w <= 0 || h <= 0 || len(pix) != w*h*4 || len(pix) > maxGraphicsBytes {
		return 0
	}
	if id == 0 {
		id = t.nextImageIDLocked(0)
	}
	for len(t.imageOrder) >= maxGraphicsImages ||
		t.imageBytes+len(pix) > maxGraphicsBytes {
		if len(t.imageOrder) == 0 {
			return 0
		}
		old := t.imageOrder[0]
		t.imageOrder = t.imageOrder[1:]
		if img := t.images[old]; img != nil {
			t.imageBytes -= len(img.pix)
			delete(t.images, old)
			t.dropImagePlacementsLocked(old)
		}
	}
	if t.images == nil {
		t.images = make(map[uint32]*graphicImage, maxGraphicsImages)
	}
	t.rev++
	t.images[id] = &graphicImage{id: id, protocol: protocol, w: w, h: h,
		pix: pix, rev: t.rev}
	t.imageOrder = append(t.imageOrder, id)
	t.imageBytes += len(pix)
	return id
}

// nextImageIDLocked выдаёт свободный id (не 0 и не занятый).
func (t *Terminal) nextImageIDLocked(hint uint32) uint32 {
	if hint != 0 && t.images[hint] == nil {
		return hint
	}
	for i := 0; i <= len(t.images); i++ {
		t.imageSeq++
		if t.imageSeq == 0 {
			t.imageSeq = 1
		}
		if t.images[t.imageSeq] == nil {
			return t.imageSeq
		}
	}
	return 0
}

// dropImagePlacementsLocked убирает размещения изображения со всех экранов.
func (t *Terminal) dropImagePlacementsLocked(id uint32) {
	filter := func(s *screen) {
		keep := s.images[:0]
		for _, pl := range s.images {
			if pl.imageID != id {
				keep = append(keep, pl)
			}
		}
		s.images = keep
	}
	if t.main != nil {
		filter(t.main)
	}
	if t.alt != nil {
		filter(t.alt)
	}
}

// addPlacementLocked добавляет размещение, соблюдая предел числа.
func (t *Terminal) addPlacementLocked(s *screen, pl graphicPlacement) {
	if pl.pid == 0 {
		t.placeSeq++
		if t.placeSeq == 0 {
			t.placeSeq = 1
		}
		pl.pid = t.placeSeq
	}
	if len(s.images) >= maxGraphicsPlacements {
		copy(s.images, s.images[1:])
		s.images = s.images[:len(s.images)-1]
	}
	s.images = append(s.images, pl)
	t.touch()
}

// clampPositive ограничивает значение отрезком [0, hi].
func clampPositive(v, hi int) int {
	if v < 0 {
		return 0
	}
	if v > hi {
		return hi
	}
	return v
}

// cellsUp округляет вверх размер в клетках до целого (>=1).
func cellsUp(v float64) int {
	if v <= 0 {
		return 1
	}
	return int(math.Ceil(v - 1e-9))
}

// clampPlacement отбрасывает заведомо некорректные/огромные размеры.
func (s *screen) clampPlacement(pl graphicPlacement) (graphicPlacement, bool) {
	if pl.cols <= 0 || pl.rows <= 0 || math.IsNaN(pl.cols) ||
		math.IsNaN(pl.rows) || math.IsInf(pl.cols, 0) ||
		math.IsInf(pl.rows, 0) {
		return pl, false
	}
	if pl.cols > float64(s.cols)*float64(maxGraphicsDim) ||
		pl.rows > float64(s.rows)*float64(maxGraphicsDim) {
		return pl, false
	}
	return pl, true
}

// advanceCursorForImage переводит курсор в начало строки под изображением
// (rows - высота в клетках) с прокруткой экрана при необходимости.
func (t *Terminal) advanceCursorForImage(rows int) {
	if rows <= 0 {
		return
	}
	s := t.cur
	s.cx = 0
	s.wrapNext = false
	if s.cy+rows <= s.rows {
		s.cy += rows
		return
	}
	over := s.cy + rows - s.rows
	s.scrollUp(over, t.bg())
	s.cy = s.rows - 1
}

// imageToRGBA приводит декодированное image.Image к RGBA (premultiplied).
func imageToRGBA(src image.Image) *image.RGBA {
	if r, ok := src.(*image.RGBA); ok && r.Bounds().Min == (image.Point{}) {
		return r
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// decodeEncodedGraphic декодирует PNG/JPEG/GIF с проверкой размеров до
// полного декодирования (защита от decompression bomb).
func decodeEncodedGraphic(data []byte) (*image.RGBA, error) {
	if len(data) == 0 || len(data) > maxGraphicsEncoded {
		return nil, errGraphicTooLarge
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, errGraphicBadData
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxGraphicsDim ||
		cfg.Height > maxGraphicsDim || cfg.Width*cfg.Height > maxGraphicsPixels {
		return nil, errGraphicTooLarge
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errGraphicBadData
	}
	rgba := imageToRGBA(img)
	return rgba, nil
}

// rawPixToRGBA преобразует сырые пиксели kitty (RGB/RGBA) в RGBA.
// 32-битный формат задаёт прямую альфу - премультиплицируем (как image.RGBA).
func rawPixToRGBA(data []byte, w, h, bpp int) ([]byte, bool) {
	if w <= 0 || h <= 0 || w > maxGraphicsDim || h > maxGraphicsDim ||
		w*h > maxGraphicsPixels || (bpp != 3 && bpp != 4) {
		return nil, false
	}
	need := w * h * bpp
	if len(data) != need {
		return nil, false
	}
	out := make([]byte, w*h*4)
	if bpp == 3 {
		for i, j := 0, 0; i < need; i, j = i+3, j+4 {
			out[j] = data[i]
			out[j+1] = data[i+1]
			out[j+2] = data[i+2]
			out[j+3] = 0xff
		}
		return out, true
	}
	for i := 0; i < need; i += 4 {
		a := uint32(data[i+3])
		out[i] = uint8(uint32(data[i]) * a / 255)
		out[i+1] = uint8(uint32(data[i+1]) * a / 255)
		out[i+2] = uint8(uint32(data[i+2]) * a / 255)
		out[i+3] = data[i+3]
	}
	return out, true
}

// --- iTerm2 (OSC 1337) ----------------------------------------------------

// executeOSC1337 разбирает OSC 1337 iTerm2: поддерживается только
// inline-изображение File=... (остальные подкоманды игнорируются).
func (t *Terminal) executeOSC1337(data string) {
	if t.graphicsMask&GraphicsITerm2Mask == 0 {
		return
	}
	if !strings.HasPrefix(data, itermFilePrefix) {
		return
	}
	rest := data[len(itermFilePrefix):]
	colon := strings.IndexByte(rest, ':')
	if colon < 0 {
		return
	}
	args, payload := rest[:colon], rest[colon+1:]
	width, height := 0.0, 0.0
	widthUnit, heightUnit := "", ""
	preserve, inline, noMove := true, true, false
	for _, seg := range strings.Split(args, ";") {
		k, v, ok := strings.Cut(seg, "=")
		if !ok {
			continue
		}
		switch k {
		case "width":
			width, widthUnit = parseItermDim(v)
		case "height":
			height, heightUnit = parseItermDim(v)
		case "preserveAspectRatio":
			preserve = v != "0"
		case "inline":
			inline = v != "0"
		case "doNotMoveCursor":
			noMove = v != "0"
		}
	}
	if !inline {
		return
	}
	if len(payload) > maxGraphicsB64 {
		t.logWarn("iterm2 image too large", "bytes", len(payload))
		return
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil || len(raw) == 0 || len(raw) > maxGraphicsEncoded {
		t.logWarn("iterm2 image bad payload", "err", err)
		return
	}
	rgba, err := decodeEncodedGraphic(raw)
	if err != nil {
		t.logWarn("iterm2 image decode failed", "err", err)
		return
	}
	iw, ih := rgba.Bounds().Dx(), rgba.Bounds().Dy()
	id := t.storeGraphicLocked(0, GraphicsITerm2, iw, ih, rgba.Pix)
	if id == 0 {
		return
	}
	cw, ch := t.cellMetrics()
	cols, rows := itermCellSize(width, widthUnit, height, heightUnit,
		preserve, iw, ih, cw, ch, float64(t.cur.cols), float64(t.cur.rows))
	pl := graphicPlacement{imageID: id, protocol: GraphicsITerm2,
		col: t.cur.cx, row: t.cur.cy, cols: cols, rows: rows}
	if cl, ok := t.cur.clampPlacement(pl); !ok {
		t.dropImagePlacementsLocked(id)
		return
	} else {
		pl = cl
	}
	t.addPlacementLocked(t.cur, pl)
	if !noMove {
		t.advanceCursorForImage(cellsUp(rows))
	}
	t.touch()
}

// parseItermDim разбирает width/height iTerm2: N (клетки), Npx, N%.
func parseItermDim(v string) (float64, string) {
	v = strings.TrimSpace(v)
	if v == "" || v == "auto" {
		return 0, ""
	}
	unit := ""
	if strings.HasSuffix(v, "px") {
		unit, v = "px", strings.TrimSuffix(v, "px")
	} else if strings.HasSuffix(v, "%") {
		unit, v = "%", strings.TrimSuffix(v, "%")
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || f <= 0 || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, ""
	}
	return f, unit
}

// itermCellSize вычисляет размер размещения iTerm2 в клетках.
func itermCellSize(width float64, wUnit string, height float64, hUnit string,
	preserve bool, iw, ih int, cw, ch, termCols, termRows float64) (float64, float64) {
	cellW, cellH := 0.0, 0.0
	switch wUnit {
	case "px":
		cellW = width / cw
	case "%":
		cellW = termCols * width / maxPercent
	case "":
		cellW = width
	}
	switch hUnit {
	case "px":
		cellH = height / ch
	case "%":
		cellH = termRows * height / maxPercent
	case "":
		cellH = height
	}
	natW, natH := float64(iw)/cw, float64(ih)/ch
	switch {
	case cellW <= 0 && cellH <= 0:
		return natW, natH
	case cellW > 0 && cellH <= 0:
		if preserve {
			return cellW, cellW * (natH / natW)
		}
		return cellW, natH
	case cellW <= 0 && cellH > 0:
		if preserve {
			return cellH * (natW / natH), cellH
		}
		return natW, cellH
	default:
		if !preserve {
			return cellW, cellH
		}
		s := cellW / natW
		if sy := cellH / natH; sy < s {
			s = sy
		}
		return natW * s, natH * s
	}
}

// --- подключение парсера -------------------------------------------------

// executeDCS обрабатывает DCS-строку: sixel (DCS ... q) или отбрасывает.
func (t *Terminal) executeDCS(buf []byte) {
	if len(buf) > 0 && t.graphicsEnabled(GraphicsSixelMask) {
		if params, data, ok := splitSixelDCS(buf); ok {
			t.executeSixel(params, data)
			return
		}
	}
	t.logUnsupported("dcs", 0)
}

// executeAPC обрабатывает APC-строку: kitty (APC G) или отбрасывает.
func (t *Terminal) executeAPC(buf []byte) {
	if len(buf) > 0 && buf[0] == 'G' {
		if t.graphicsEnabled(GraphicsKittyMask) {
			t.executeKittyGraphics(string(buf[1:]))
		}
		return
	}
	t.logUnsupported("apc", 0)
}

// graphicsEnabled сообщает, разрешён ли протокол (под t.mu).
func (t *Terminal) graphicsEnabled(mask GraphicsMask) bool {
	return t.graphicsMask&mask != 0
}

// splitSixelDCS отделяет параметры DCS до 'q' от данных sixel.
func splitSixelDCS(buf []byte) (params, data []byte, ok bool) {
	for i := 0; i < len(buf); i++ {
		c := buf[i]
		if c == 'q' {
			return buf[:i], buf[i+1:], true
		}
		if (c >= '0' && c <= '9') || c == ';' || c == ':' {
			continue
		}
		return nil, nil, false
	}
	return nil, nil, false
}

// --- sixel ---------------------------------------------------------------

// sixelImage - результат декодирования.
type sixelImage struct {
	w, h int
	pix  []byte
}

// executeSixel декодирует sixel-данные и ставит изображение в курсор.
func (t *Terminal) executeSixel(params, data []byte) {
	p2 := parseSixelParams(params)
	bg := color.RGBA{R: 0, G: 0, B: 0, A: 0xff}
	if t.theme != nil {
		bg = t.theme.Background
		bg.A = 0xff
	}
	img, err := decodeSixel(data, p2 != 0, bg)
	if err != nil {
		t.logWarn("sixel decode failed", "err", err)
		return
	}
	id := t.storeGraphicLocked(0, GraphicsSixel, img.w, img.h, img.pix)
	if id == 0 {
		return
	}
	cw, ch := t.cellMetrics()
	cols, rows := float64(img.w)/cw, float64(img.h)/ch
	pl := graphicPlacement{imageID: id, protocol: GraphicsSixel,
		col: t.cur.cx, row: t.cur.cy, cols: cols, rows: rows}
	if cl, ok := t.cur.clampPlacement(pl); !ok {
		t.dropImagePlacementsLocked(id)
		return
	} else {
		pl = cl
	}
	t.addPlacementLocked(t.cur, pl)
	t.advanceCursorForImage(cellsUp(rows))
	t.touch()
}

// parseSixelParams возвращает P2 (фон) из DCS-параметров sixel.
func parseSixelParams(params []byte) int {
	parts := strings.Split(string(params), ";")
	if len(parts) >= 2 {
		if v, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
			return v
		}
	}
	return 0
}

// decodeSixel разбирает поток sixel в RGBA. Первый проход определяет
// размеры (с лимитами), второй рисует пиксели.
func decodeSixel(data []byte, useBg bool, bg color.RGBA) (sixelImage, error) {
	maxX, maxY, ph, pv, err := scanSixel(data)
	if err != nil {
		return sixelImage{}, err
	}
	w, h := maxX, maxY
	if ph > 0 {
		w = ph
	}
	if pv > 0 {
		h = pv
	}
	if w <= 0 || h <= 0 || w > maxGraphicsDim || h > maxGraphicsDim ||
		w*h > maxGraphicsPixels {
		return sixelImage{}, errGraphicTooLarge
	}
	out := sixelImage{w: w, h: h, pix: make([]byte, w*h*4)}
	if useBg {
		for i := 0; i < len(out.pix); i += 4 {
			out.pix[i], out.pix[i+1], out.pix[i+2], out.pix[i+3] =
				bg.R, bg.G, bg.B, 0xff
		}
	}
	var pal [sixelMaxColors]color.RGBA
	pal[0] = color.RGBA{R: 0, G: 0, B: 0, A: 0xff}
	cur := pal[0]
	x, y := 0, 0
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case c == '#':
			reg, def, col, next := parseSixelColor(data, i+1)
			if next > i+1 {
				if def {
					pal[reg] = col
				} else {
					cur = pal[reg]
				}
				i = next - 1
			}
		case c == '"':
			_, next := skipSixelNumbers(data, i+1)
			i = next - 1
		case c == '!':
			n, next := parseSixelCount(data, i+1)
			if next < len(data) && data[next] >= sixelCharMin &&
				data[next] <= '~' {
				drawSixelBand(out, x, y, data[next], n, cur, useBg, bg)
				x += n
				i = next
			} else {
				i = next - 1
			}
		case c == '$':
			x = 0
		case c == '-':
			x = 0
			y += sixelBandBits
		case c >= sixelCharMin && c <= '~':
			drawSixelBand(out, x, y, c, 1, cur, useBg, bg)
			x++
		}
	}
	return out, nil
}

// drawSixelBand рисует n одинаковых sixel-символов в колонках x..x+n-1.
func drawSixelBand(out sixelImage, x, y int, ch byte, n int,
	col color.RGBA, useBg bool, bg color.RGBA) {
	bits := ch - sixelCharMin
	for k := 0; k < n; k++ {
		px := x + k
		if px < 0 || px >= out.w {
			continue
		}
		for b := 0; b < sixelBandBits; b++ {
			py := y + b
			if py < 0 || py >= out.h {
				continue
			}
			o := (py*out.w + px) * 4
			if bits&(1<<uint(b)) != 0 {
				out.pix[o], out.pix[o+1], out.pix[o+2], out.pix[o+3] =
					col.R, col.G, col.B, 0xff
			} else if useBg {
				out.pix[o], out.pix[o+1], out.pix[o+2], out.pix[o+3] =
					bg.R, bg.G, bg.B, 0xff
			}
		}
	}
}

// scanSixel определяет размеры изображения без рисования.
func scanSixel(data []byte) (w, h, ph, pv int, err error) {
	x, y := 0, 0
	maxX, maxY := 0, 0
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case c == '#':
			_, _, _, next := parseSixelColor(data, i+1)
			if next > i+1 {
				i = next - 1
			}
		case c == '"':
			vals, next := skipSixelNumbers(data, i+1)
			if len(vals) >= 4 {
				ph, pv = vals[2], vals[3]
			} else if len(vals) >= 2 {
				ph, pv = vals[0], vals[1]
			}
			if ph > maxGraphicsDim || pv > maxGraphicsDim ||
				ph*pv > maxGraphicsPixels {
				return 0, 0, 0, 0, errGraphicTooLarge
			}
			i = next - 1
		case c == '!':
			n, next := parseSixelCount(data, i+1)
			if next < len(data) && data[next] >= sixelCharMin &&
				data[next] <= '~' {
				x += n
				if x > maxX {
					maxX = x
				}
				if maxX > maxGraphicsDim {
					return 0, 0, 0, 0, errGraphicTooLarge
				}
				i = next
			} else {
				i = next - 1
			}
		case c == '$':
			x = 0
		case c == '-':
			x = 0
			y += sixelBandBits
		case c >= sixelCharMin && c <= '~':
			x++
			if x > maxX {
				maxX = x
			}
		}
		if y+sixelBandBits > maxY {
			maxY = y + sixelBandBits
		}
		if maxX > maxGraphicsDim || maxY > maxGraphicsDim ||
			maxX*maxY > maxGraphicsPixels {
			return 0, 0, 0, 0, errGraphicTooLarge
		}
	}
	return maxX, maxY, ph, pv, nil
}

// skipSixelNumbers разбирает список чисел через ';' (raster attributes).
func skipSixelNumbers(data []byte, i int) ([]int, int) {
	var vals []int
	for i < len(data) {
		start := i
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			i++
		}
		if i == start {
			return vals, i
		}
		v, err := strconv.Atoi(string(data[start:i]))
		if err != nil {
			v = 0
		}
		if len(vals) < 4 {
			vals = append(vals, v)
		}
		if i < len(data) && data[i] == ';' {
			i++
			continue
		}
		return vals, i
	}
	return vals, i
}

// parseSixelCount разбирает число повтора после '!'.
func parseSixelCount(data []byte, i int) (int, int) {
	start := i
	for i < len(data) && data[i] >= '0' && data[i] <= '9' {
		i++
	}
	if i == start {
		return 1, i
	}
	n, err := strconv.Atoi(string(data[start:i]))
	if err != nil || n <= 0 {
		return 1, i
	}
	return n, i
}

// parseSixelColor разбирает #reg[;type;...]. Возвращает регистр, признак
// определения цвета, цвет и позицию после конструкции (next == i - мусор).
func parseSixelColor(data []byte, i int) (reg int, def bool,
	col color.RGBA, next int) {
	start := i
	for i < len(data) && data[i] >= '0' && data[i] <= '9' {
		i++
	}
	if i == start {
		return 0, false, col, i
	}
	r, err := strconv.Atoi(string(data[start:i]))
	if err != nil || r < 0 || r >= sixelMaxColors {
		return 0, false, col, i
	}
	if i >= len(data) || data[i] != ';' {
		return r, false, col, i
	}
	i++
	var vals []int
	for i < len(data) {
		st := i
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			i++
		}
		if i > st {
			v, err := strconv.Atoi(string(data[st:i]))
			if err != nil {
				v = 0
			}
			vals = append(vals, v)
		}
		if i < len(data) && data[i] == ';' {
			i++
			continue
		}
		break
	}
	if len(vals) == 0 {
		return r, false, col, i
	}
	switch vals[0] {
	case 1:
		if len(vals) >= 4 {
			h := vals[1] % 360
			s := clampPositive(vals[2], sixelPercentMax)
			l := clampPositive(vals[3], sixelPercentMax)
			return r, true, hslToRGB(h, s, l), i
		}
	case 2:
		if len(vals) >= 4 {
			col = color.RGBA{
				R: uint8(clampPositive(vals[1], sixelPercentMax) * 255 / 100),
				G: uint8(clampPositive(vals[2], sixelPercentMax) * 255 / 100),
				B: uint8(clampPositive(vals[3], sixelPercentMax) * 255 / 100),
				A: 0xff,
			}
			return r, true, col, i
		}
	}
	return r, false, col, i
}

// hslToRGB преобразует HSL (h 0..359, s/l 0..100) в RGBA.
func hslToRGB(h, s, l int) color.RGBA {
	sf, lf := float64(s)/100, float64(l)/100
	c := (1 - math.Abs(2*lf-1)) * sf
	x := c * (1 - math.Abs(math.Mod(float64(h)/60, 2)-1))
	m := lf - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return color.RGBA{
		R: uint8(math.Round((r + m) * 255)),
		G: uint8(math.Round((g + m) * 255)),
		B: uint8(math.Round((b + m) * 255)),
		A: 0xff,
	}
}

// --- kitty graphics ------------------------------------------------------

// kittyControl - разобранные параметры APC G.
type kittyControl struct {
	action   string
	format   int
	medium   string
	compress string
	imageID  uint32
	placeID  uint32
	del      string
	widthPx  int
	heightPx int
	cols     int
	rows     int
	srcX     int
	srcY     int
	srcW     int
	srcH     int
	offX     int
	offY     int
	z        int
	cursorC  int
	quiet    int
	more     int
}

// parseKittyControl разбирает control-часть APC G (key=value через ',').
func parseKittyControl(s string) kittyControl {
	c := kittyControl{action: "t", format: 32, medium: "d"}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		if k == "i" || k == "p" {
			id, err := strconv.ParseUint(v, kittyIDBase, kittyIDBits)
			if err != nil {
				return kittyControl{}
			}
			if k == "i" {
				c.imageID = uint32(id)
			} else {
				c.placeID = uint32(id)
			}
			continue
		}
		n, _ := strconv.Atoi(v)
		switch k {
		case "a":
			c.action = v
		case "f":
			c.format = n
		case "t":
			c.medium = v
		case "o":
			c.compress = v
		case "d":
			c.del = v
		case "s":
			c.widthPx = n
		case "v":
			c.heightPx = n
		case "c":
			c.cols = n
		case "r":
			c.rows = n
		case "x":
			c.srcX = n
		case "y":
			c.srcY = n
		case "w":
			c.srcW = n
		case "h":
			c.srcH = n
		case "X":
			c.offX = n
		case "Y":
			c.offY = n
		case "z":
			c.z = n
		case "C":
			c.cursorC = n
		case "q":
			c.quiet = n
		case "m":
			c.more = n
		}
	}
	return c
}

// kittyReply отправляет ответ APC G (с учётом тихого режима q).
func (t *Terminal) kittyReply(id uint32, msg string, quiet int) {
	if quiet >= 2 {
		return
	}
	if msg == "OK" && quiet >= 1 {
		return
	}
	if id == 0 {
		id = kittyDefaultReplyID
	}
	t.queueReply([]byte("\x1b_Gi=" + strconv.FormatUint(uint64(id), 10) +
		";" + msg + "\x1b\\"))
}

// executeKittyGraphics обрабатывает тело APC G (control;payload).
func (t *Terminal) executeKittyGraphics(body string) {
	ctrlStr, payload, hasPayload := strings.Cut(body, ";")
	c := parseKittyControl(ctrlStr)
	if c.action == "" {
		t.kitty = kittyPending{}
		return
	}
	if c.action == "q" {
		t.kittyReply(c.imageID, "OK", c.quiet)
		return
	}
	// Чанки: m=1 накапливает, m=0 (или отсутствует) завершает.
	if t.kitty.active {
		if c.more == 1 {
			if len(t.kitty.payload)+len(payload) > maxGraphicsB64 {
				t.kitty = kittyPending{}
				t.kittyReply(c.imageID, "E2BIG", c.quiet)
				return
			}
			t.kitty.payload += payload
			return
		}
		first := parseKittyControl(t.kitty.control)
		payload = t.kitty.payload + payload
		t.kitty = kittyPending{}
		c = first
		c.more = 0
		hasPayload = true
	}
	if c.more == 1 {
		if len(payload) > maxGraphicsB64 {
			t.kittyReply(c.imageID, "E2BIG", c.quiet)
			return
		}
		t.kitty = kittyPending{active: true, control: ctrlStr, payload: payload}
		return
	}
	t.execKittyCommand(c, payload, hasPayload)
}

// execKittyCommand выполняет завершённую команду kitty.
func (t *Terminal) execKittyCommand(c kittyControl, payload string, hasPayload bool) {
	replyErr := func(code string) { t.kittyReply(c.imageID, code, c.quiet) }
	if c.compress != "" {
		// Сжатие данных (o=z) не поддерживается в v1 (допускаем только
		// пустое значение).
		replyErr("ENOTSUP")
		return
	}
	if c.medium != "" && c.medium != "d" {
		// Файл, временный файл и общая память: чтение локальных файлов
		// не поддерживается (безопасность, SPEC IMG).
		replyErr("ENOTSUP")
		return
	}
	switch c.action {
	case "d", "D":
		t.kittyDelete(c, c.action == "D")
		if c.action == "d" || c.del == "a" || c.del == "A" {
			t.kittyReply(c.imageID, "OK", c.quiet)
		}
	case "p":
		t.kittyPlace(c)
	case "t", "T":
		if !hasPayload {
			replyErr("EINVAL")
			return
		}
		if len(payload) > maxGraphicsB64 {
			replyErr("E2BIG")
			return
		}
		raw, err := base64.StdEncoding.DecodeString(payload)
		if err != nil || len(raw) == 0 || len(raw) > maxGraphicsEncoded {
			replyErr("EINVAL")
			return
		}
		var rgba *image.RGBA
		var w, h int
		switch c.format {
		case 24:
			w, h = c.widthPx, c.heightPx
			pix, ok := rawPixToRGBA(raw, w, h, 3)
			if !ok {
				replyErr("EINVAL")
				return
			}
			rgba = &image.RGBA{Pix: pix, Stride: w * 4,
				Rect: image.Rect(0, 0, w, h)}
		case 32:
			w, h = c.widthPx, c.heightPx
			pix, ok := rawPixToRGBA(raw, w, h, 4)
			if !ok {
				replyErr("EINVAL")
				return
			}
			rgba = &image.RGBA{Pix: pix, Stride: w * 4,
				Rect: image.Rect(0, 0, w, h)}
		case 100:
			r, err := decodeEncodedGraphic(raw)
			if err != nil {
				replyErr("EINVAL")
				return
			}
			rgba = r
			w, h = r.Bounds().Dx(), r.Bounds().Dy()
		default:
			replyErr("ENOTSUP")
			return
		}
		if (c.format == 24 || c.format == 32) &&
			(c.widthPx != w || c.heightPx != h) {
			replyErr("EINVAL")
			return
		}
		id := t.storeGraphicLocked(c.imageID, GraphicsKitty, w, h, rgba.Pix)
		if id == 0 {
			replyErr("EINVAL")
			return
		}
		t.touch()
		if c.action == "T" {
			pl := c
			pl.imageID = id
			t.kittyPlaceWithImage(pl)
			return
		}
		t.kittyReply(id, "OK", c.quiet)
	case "f":
		// Анимация кадров не поддерживается в v1.
		replyErr("ENOTSUP")
	default:
		replyErr("EINVAL")
	}
}

// kittyPlace ставит ранее переданное изображение (a=p).
func (t *Terminal) kittyPlace(c kittyControl) {
	if t.images[c.imageID] == nil {
		t.kittyReply(c.imageID, "ENOENT", c.quiet)
		return
	}
	if !t.kittyPlaceWithImage(c) {
		return
	}
	t.kittyReply(c.imageID, "OK", c.quiet)
}

// kittyPlaceWithImage создаёт размещение изображения и двигает курсор.
func (t *Terminal) kittyPlaceWithImage(c kittyControl) bool {
	img := t.images[c.imageID]
	if img == nil {
		t.kittyReply(c.imageID, "ENOENT", c.quiet)
		return false
	}
	cw, ch := t.cellMetrics()
	cols, rows := kittyCellSize(c, img.w, img.h, cw, ch)
	if cols <= 0 || rows <= 0 {
		t.kittyReply(c.imageID, "EINVAL", c.quiet)
		return false
	}
	sx, sy := clampPositive(c.srcX, img.w-1), clampPositive(c.srcY, img.h-1)
	sw, sh := c.srcW, c.srcH
	if sw <= 0 {
		sw = img.w - sx
	}
	if sh <= 0 {
		sh = img.h - sy
	}
	if sx+sw > img.w {
		sw = img.w - sx
	}
	if sy+sh > img.h {
		sh = img.h - sy
	}
	pl := graphicPlacement{
		pid: c.placeID, imageID: img.id, protocol: GraphicsKitty,
		col: t.cur.cx, row: t.cur.cy,
		cols: cols, rows: rows,
		offX: float64(c.offX) / cw, offY: float64(c.offY) / ch,
		srcX: sx, srcY: sy, srcW: sw, srcH: sh, z: c.z,
	}
	cl, ok := t.cur.clampPlacement(pl)
	if !ok {
		t.kittyReply(c.imageID, "EINVAL", c.quiet)
		return false
	}
	t.addPlacementLocked(t.cur, cl)
	if c.cursorC == 0 {
		t.advanceCursorForImage(cellsUp(rows))
	}
	return true
}

// kittyCellSize вычисляет размер размещения в клетках по параметрам kitty.
func kittyCellSize(c kittyControl, iw, ih int, cw, ch float64) (float64, float64) {
	if iw <= 0 || ih <= 0 || cw <= 0 || ch <= 0 {
		return 0, 0
	}
	natW, natH := float64(iw)/cw, float64(ih)/ch
	switch {
	case c.cols > 0 && c.rows > 0:
		return float64(c.cols), float64(c.rows)
	case c.cols > 0:
		return float64(c.cols), float64(c.cols) * (natH / natW)
	case c.rows > 0:
		return float64(c.rows) * (natW / natH), float64(c.rows)
	default:
		return natW, natH
	}
}

// kittyDelete выполняет a=d/D по полю d=.
func (t *Terminal) kittyDelete(c kittyControl, freeData bool) {
	del := c.del
	target := t.cur
	match := func(pl *graphicPlacement) bool {
		switch del {
		case "", "a", "A":
			return true
		case "i", "I":
			return pl.imageID == c.imageID
		case "p", "P":
			return pl.pid == c.placeID
		case "c", "C":
			return pl.col == target.cx && pl.row == target.cy
		case "x", "X":
			return pl.col == c.cols
		case "y", "Y":
			return pl.row == c.rows
		case "z", "Z":
			return pl.z == c.z
		}
		return false
	}
	scr := func(s *screen) {
		keep := s.images[:0]
		for i := range s.images {
			if match(&s.images[i]) {
				if freeData && del != "p" && del != "P" && del != "c" &&
					del != "C" {
					t.dropImageDataLocked(s.images[i].imageID)
				}
				continue
			}
			keep = append(keep, s.images[i])
		}
		s.images = keep
	}
	scr(t.main)
	scr(t.alt)
	if del == "i" || del == "I" || del == "a" || del == "A" {
		if freeData || del == "i" || del == "I" || del == "a" ||
			del == "A" {
			t.dropImageDataLocked(c.imageID)
		}
	}
	t.touch()
}

// dropImageDataLocked удаляет данные изображения из кэша.
func (t *Terminal) dropImageDataLocked(id uint32) {
	if id == 0 {
		return
	}
	if img := t.images[id]; img != nil {
		t.imageBytes -= len(img.pix)
		delete(t.images, id)
	}
	for i, x := range t.imageOrder {
		if x == id {
			t.imageOrder = append(t.imageOrder[:i], t.imageOrder[i+1:]...)
			break
		}
	}
}

// --- ошибки графики ------------------------------------------------------

// graphicError - внутренняя ошибка разбора графики.
type graphicError struct{ msg string }

func (e *graphicError) Error() string { return e.msg }

var (
	errGraphicBadData  = &graphicError{"bad graphics data"}
	errGraphicTooLarge = &graphicError{"graphics data too large"}
)
