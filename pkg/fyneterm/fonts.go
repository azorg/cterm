// File: "fonts.go"

package fyneterm

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Начертания, которые нужны терминалу.
const (
	faceRegular = iota
	faceBold
	faceItalic
	faceBoldItalic
	numFaces
)

// systemFontDirs - каталоги, в которых ищем шрифты (Linux, macOS, Windows).
var systemFontDirs = []string{
	"/usr/share/fonts",
	"/usr/local/share/fonts",
	"~/.local/share/fonts",
	"~/.fonts",
	"/System/Library/Fonts",
	"/Library/Fonts",
	"C:/Windows/Fonts",
}

// monospaceCandidates - имена файлов моноширинных шрифтов, которые
// пробуются по порядку, если fontconfig недоступен.
var monospaceCandidates = []string{
	"DejaVuSansMono.ttf",
	"JetBrainsMono-Regular.ttf",
	"JetBrainsMonoNL-Regular.ttf",
	"LiberationMono-Regular.ttf",
	"NotoSansMono-Regular.ttf",
	"UbuntuMono-R.ttf",
	"Consola.ttf",
	"Menlo.ttc",
}

// fallbackCandidates - шрифты-заглушки для символов, отсутствующих в
// основном шрифте: CJK, символы, эмодзи, Nerd Font (powerline).
var fallbackCandidates = []string{
	"DejaVuSans.ttf",
	"NotoSansSymbols-Regular.ttf",
	"Symbola_hint.ttf",
	"DroidSansFallbackFull.ttf",
	"NotoSansCJK-Regular.ttc",
	"NotoColorEmoji.ttf",
	"JetBrainsMonoNerdFont-Regular.ttf",
	"FreeSans.ttf",
}

// loadedFace - загруженное начертание с кэшем «есть ли глиф».
type loadedFace struct {
	face font.Face
	sfnt *sfnt.Font
	buf  sfnt.Buffer
	mu   sync.Mutex
	has  map[rune]bool

	// basePPEM - размер БАЗОВОГО кегля (без масштаба экрана) в 26.6;
	// metricScale - во сколько раз пиксельные метрики больше базовых.
	basePPEM    fixed.Int26_6
	metricScale float64

	// box - начертание для псевдографики (U+2500..U+259F): его em-бокс
	// растянут ровно до клетки, чтобы штрихи смыкались при любом масштабе.
	box font.Face

	// glyphs - кэш растрированных масок глифов (см. glyphMask).
	glyphs glyphCache
}

// glyphMask - растрированная маска глифа для кэша начертания.
//
// Растеризация глифа - самая дорогая операция кадра (замеры 2026.11.23 на
// ARMv7/llvmpipe: ~30 мкс на клетку, кадр 180x45 - около 250 мс), а маска
// глифа не зависит ни от цвета (цвет накладывается при выводе), ни от
// положения: основная точка всегда ЦЕЛАЯ (drawText округляет penX), а
// x/image при целой точке растеризует глиф без субпиксельного сдвига.
// Поэтому кэш ключуется только парой «руна + начертание».
type glyphMask struct {
	img *image.Alpha
	dx  int // смещение маски от точки Dot (пиксели)
	dy  int
}

// glyphKey - ключ кэша масок: руна и признак начертания псевдографики.
type glyphKey struct {
	r   rune
	box bool
}

// glyphCache - кэш масок глифов начертания (доступен из UI-потока
// отрисовки и из тестов разных горутин).
type glyphCache struct {
	mu sync.Mutex
	m  map[glyphKey]*glyphMask
}

// mask возвращает (и кэширует) маску глифа руны r для начертания face.
func (f *loadedFace) mask(face font.Face, r rune, box bool) *glyphMask {
	if face == nil {
		return nil
	}
	key := glyphKey{r: r, box: box}
	// Замок держится и при растрировании: font.Face (x/image) хранит
	// внутри рабочий буфер и не допускает параллельных Glyph.
	f.glyphs.mu.Lock()
	defer f.glyphs.mu.Unlock()
	if g, ok := f.glyphs.m[key]; ok {
		return g
	}
	g := rasterizeGlyph(face, r)
	if f.glyphs.m == nil {
		f.glyphs.m = make(map[glyphKey]*glyphMask)
	}
	f.glyphs.m[key] = g
	return g
}

// rasterizeGlyph растрирует глиф в маску оттенков серого.
//
// Маска строится в собственных координатах: (dx, dy) - смещение её левого
// верхнего угла от точки вывода (Dot) базовой линии, так что наложение
// маски в точку (x, y) даёт ровно тот же результат, что и font.Drawer с
// Dot=(x, y).
//
// Границы берутся у самого растеризатора (face.Glyph), а НЕ у
// GlyphBounds: последний возвращает НЕхинтованный векторный бокс, и маска
// по нему обрезала бы штрихи (щели в вертикальных линиях, проверено
// Test_Render_BoxGlyphTilesAtScale).
func rasterizeGlyph(face font.Face, r rune) *glyphMask {
	dr, mask, maskp, _, ok := face.Glyph(fixed.Point26_6{}, r)
	if !ok || mask == nil || dr.Empty() {
		return &glyphMask{img: image.NewAlpha(image.Rect(0, 0, 0, 0))}
	}
	out := image.NewAlpha(image.Rect(0, 0, dr.Dx(), dr.Dy()))
	mb := mask.Bounds()
	for y := 0; y < dr.Dy(); y++ {
		for x := 0; x < dr.Dx(); x++ {
			sp := image.Pt(maskp.X+x, maskp.Y+y)
			if !sp.In(mb) {
				continue
			}
			c := color.AlphaModel.Convert(mask.At(sp.X, sp.Y)).(color.Alpha)
			out.SetAlpha(x, y, c)
		}
	}
	return &glyphMask{img: out, dx: dr.Min.X, dy: dr.Min.Y}
}

// hasGlyph сообщает, есть ли в шрифте глиф для руны.
func (f *loadedFace) hasGlyph(r rune) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if v, ok := f.has[r]; ok {
		return v
	}
	idx, err := f.sfnt.GlyphIndex(&f.buf, r)
	v := err == nil && idx != 0
	f.has[r] = v
	return v
}

// fontSet - основной шрифт (4 начертания), цепочка заглушек и метрики
// клетки. Создаётся один раз на виджет.
type fontSet struct {
	main     [numFaces]*loadedFace
	fallback []*loadedFace

	// boldBase/italicBase - базовое начертание обычного текста
	// (FontConfig.Style, SPEC W2a): атрибуты программы применяются поверх.
	boldBase   bool
	italicBase bool

	// syntheticBold - истинного жирного начертания нет (fontconfig отдал
	// тот же файл, что для regular): как Pango/VTE, утолщаем глиф
	// двойной отрисовкой со сдвигом (SPEC W2a). Иначе «жирный» Terminus
	// (TTF) выглядел обычным, и строчные кириллические буквы (например
	// «в») читались как прописные.
	syntheticBold bool

	cellW  float64
	cellH  float64
	ascent float64

	mu    sync.Mutex
	cache map[rune]int // руна -> индекс заглушки+1 (0 - основной шрифт)
}

// loadFontSet загружает шрифты по настройкам FontConfig с учётом
// масштаба экрана: size - размер в пунктах, scale - коэффициент
// (device pixel ratio). Метрики fontSet получаются в ПИКСЕЛЯХ.
// FontDPI - разрешение, с которым растрируются глифы терминала: размер
// шрифта в конфигурации задан в ПУНКТАХ (font.size), а Fyne рисует и
// раскладывает в пикселях, поэтому em в px = size * FontDPI / 72.
//
// Константа экспортирована, чтобы приложение могло привести кегль подписи
// панели вкладок к шрифту терминала (баг 0122).
const FontDPI = 96.0

// resolveMainFontPaths возвращает файлы четырёх начертаний основного
// шрифта. Поиск каждого начертания независим, поэтому идёт параллельно.
//
// Семантика прежняя: для regular основной файл из конфигурации важнее
// поиска; для bold/italic файл из конфигурации - резерв, если отдельного
// начертания не нашлось (текст будет без жирности, но читаемым).
func resolveMainFontPaths(cfg FontConfig) [numFaces]string {
	var paths [numFaces]string
	var wg sync.WaitGroup
	for i := 0; i < numFaces; i++ {
		if i == faceRegular && cfg.File != "" {
			paths[faceRegular] = cfg.File
			continue
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if p := findFontFile(cfg.Family, i); p != "" {
				paths[i] = p
				return
			}
			paths[i] = cfg.File
		}(i)
	}
	wg.Wait()
	return paths
}

func loadFontSet(cfg FontConfig, scale float64) (*fontSet, error) {
	if scale <= 0 {
		scale = 1
	}
	size := cfg.pt() * scale
	const dpi = FontDPI

	fs := &fontSet{cache: make(map[rune]int)}
	if st, err := ParseFontStyle(cfg.Style); err == nil {
		fs.boldBase, fs.italicBase = st.Bold(), st.Italic()
	}
	// Пути начертаний разрешаются ПАРАЛЛЕЛЬНО: fc-match - отдельный
	// процесс (~30 мс), и четыре последовательных вызова задерживали
	// старт и каждую новую вкладку на ~130 мс (CT-0037). Каждый вызов
	// ищет только своё начертание, поэтому порядок на результат не влияет.
	paths := resolveMainFontPaths(cfg)
	regularPath := paths[faceRegular]
	for i := 0; i < numFaces; i++ {
		path := paths[i]
		if i == faceBold && path != "" && path == regularPath {
			fs.syntheticBold = true
		}
		lf, err := loadFace(path, size, cfg.pt(), dpi)
		if err != nil {
			if i == faceRegular {
				// Последний резерв - встроенный Go Mono (всегда доступен).
				lf, err = loadFaceData(gomono.TTF, size, cfg.pt(), dpi)
				if err != nil {
					return nil, fmt.Errorf("%w: %v", ErrNoFont, err)
				}
			} else {
				// Нет отдельного начертания - используем обычное:
				// текст будет без жирности, но читаемым.
				lf = fs.main[faceRegular]
			}
		}
		fs.main[i] = lf
	}

	// Режим синтетического жирного (font.synthetic-bold, SPEC W2a):
	// auto - как определили выше (нет Bold-файла), on/off - принудительно.
	if mode, err := ParseSyntheticBold(cfg.SyntheticBold); err == nil {
		switch mode {
		case SyntheticBoldOn:
			fs.syntheticBold = true
		case SyntheticBoldOff:
			fs.syntheticBold = false
		}
	}

	// Заглушки ищутся параллельно (обход каталогов шрифтов), а
	// загружаются в исходном порядке fallbackCandidates: порядок важен -
	// им задаётся приоритет шрифта для символа.
	fallbackPaths := make([]string, len(fallbackCandidates))
	var fwg sync.WaitGroup
	for i, name := range fallbackCandidates {
		fwg.Add(1)
		go func(i int, name string) {
			defer fwg.Done()
			fallbackPaths[i] = findFontFileExact(name)
		}(i, name)
	}
	fwg.Wait()
	for _, path := range fallbackPaths {
		if path == "" {
			continue
		}
		lf, err := loadFace(path, size, cfg.pt(), dpi)
		if err != nil {
			continue
		}
		fs.fallback = append(fs.fallback, lf)
	}

	fs.cellW, fs.cellH, fs.ascent = fs.metrics()
	// Псевдографика: кегль подбирается так, чтобы em-бокс в точности
	// совпал с высотой клетки. Иначе при дробном масштабе хинтинг даёт
	// штрих на 1 px короче клетки и рамки mc/vim рвутся (баг 0006 при
	// HiDPI, баг 0007).
	for _, lf := range fs.main {
		if lf == nil {
			continue
		}
		em := unhintedEm(lf.sfnt, size, dpi)
		if em <= 0 {
			continue
		}
		if bf, err := newFace(lf.sfnt, size*fs.cellH/em, dpi, font.HintingNone); err == nil {
			lf.box = bf
		}
	}
	// Межстрочный интервал из конфигурации добавляется сверх em-бокса:
	// это осознанный выбор пользователя (псевдографика при этом рвётся).
	fs.cellH += cfg.LineSpacing
	return fs, nil
}

// loadFace открывает шрифт из файла (size - с масштабом, baseSize - без).
func loadFace(path string, size, baseSize, dpi float64) (*loadedFace, error) {
	if path == "" {
		return nil, os.ErrNotExist
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return loadFaceData(data, size, baseSize, dpi)
}

// loadFaceData разбирает шрифт из памяти.
//
// size - размер в пунктах С УЧЁТОМ масштаба экрана (так шрифт растеризуется),
// baseSize - кегль из конфигурации (без масштаба): по нему считаются
// метрики клетки, поэтому логический размер клетки не зависит от масштаба.
func loadFaceData(data []byte, size, baseSize, dpi float64) (*loadedFace, error) {
	sf, err := sfnt.Parse(data)
	if err != nil {
		// .ttc (коллекции) - берём первый шрифт.
		coll, cerr := sfnt.ParseCollection(data)
		if cerr != nil {
			return nil, err
		}
		sf, err = coll.Font(0)
		if err != nil {
			return nil, err
		}
	}
	ff, err := opentype.NewFace(sf, &opentype.FaceOptions{
		Size:    size,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}
	basePPEM := fixed.Int26_6(baseSize * dpi / 72 * 64)
	scale := 1.0
	if baseSize > 0 {
		scale = size / baseSize
	}
	return &loadedFace{
		face:        ff,
		sfnt:        sf,
		has:         make(map[rune]bool),
		basePPEM:    basePPEM,
		metricScale: scale,
	}, nil
}

// unhintedEm возвращает высоту em-бокса в пикселях без хинтинга.
func unhintedEm(sf *sfnt.Font, size, dpi float64) float64 {
	var buf sfnt.Buffer
	m, err := sf.Metrics(&buf, ppem(size, dpi), font.HintingNone)
	if err != nil {
		return 0
	}
	return float64(m.Ascent+m.Descent) / 64
}

// ppem переводит размер в пунктах в пиксели на em (26.6).
func ppem(size, dpi float64) fixed.Int26_6 {
	return fixed.Int26_6(size * dpi / 72 * 64)
}

// newFace создаёт начертание заданного кегля с указанным хинтингом.
func newFace(sf *sfnt.Font, size, dpi float64, h font.Hinting) (font.Face, error) {
	return opentype.NewFace(sf, &opentype.FaceOptions{Size: size, DPI: dpi, Hinting: h})
}

// metrics вычисляет размеры клетки по основному шрифту (в пикселях экрана).
//
// Кегль для метрик берётся БЕЗ масштаба экрана, а результат умножается на
// масштаб. Иначе хинтинг давал на каждом масштабе свой округлённый шаг
// (9 px при масштабе 1 и 13 px при 1.4), логическая клетка становилась
// дробной (9.29) и окно, выставленное под целое число клеток, «съезжало»
// (баг 0007). Так логическая клетка всегда равна кеглю из конфигурации.
func (fs *fontSet) metrics() (cellW, cellH, ascent float64) {
	f := fs.main[fs.baseIndex()]
	if f == nil {
		return 8, 16, 12
	}
	m, err := f.sfnt.Metrics(&f.buf, f.basePPEM, font.HintingFull)
	if err != nil {
		m = f.face.Metrics()
	}
	adv := fixed.Int26_6(0)
	if gi, err := f.sfnt.GlyphIndex(&f.buf, 'M'); err == nil {
		if a, err := f.sfnt.GlyphAdvance(&f.buf, gi, f.basePPEM, font.HintingFull); err == nil {
			adv = a
		}
	}
	cellW = float64(adv) / 64
	if cellW < 1 {
		cellW = float64(m.Height) / 128
	}
	ascent = float64(m.Ascent) / 64
	// Высота клетки - ascent+descent шрифта, БЕЗ его межстрочного зазора:
	// псевдографика (│ U+2502, █ U+2588) занимает ровно em-бокс, и если
	// брать m.Height (у Terminus он на 1 px больше), между строками
	// появляются щели - рамки mc/vim/tmux выглядят пунктирными (баг 0006).
	cellH = float64(m.Ascent+m.Descent) / 64
	if cellH < 1 {
		cellH = 16
	}
	// Пиксельные метрики = базовые x масштаб экрана (кегль один и тот же).
	cellW *= f.metricScale
	cellH *= f.metricScale
	ascent *= f.metricScale
	// Штрих блочного глифа короче em-бокса у отдельных шрифтов - у них
	// рамки будут с щелями (см. баг 0006, п.5.1); подгонять под них клетку
	// нельзя: логический размер клетки должен зависеть только от кегля,
	// иначе при смене масштаба окно «съезжает» (баг 0007).
	return cellW, cellH, ascent
}

// attrib применяет базовое начертание к атрибутам программы.
func (fs *fontSet) attrib(bold, italic bool) (bool, bool) {
	return bold || fs.boldBase, italic || fs.italicBase
}

// baseIndex возвращает индекс базового начертания (для метрик).
func (fs *fontSet) baseIndex() int {
	switch {
	case fs.boldBase && fs.italicBase:
		return faceBoldItalic
	case fs.boldBase:
		return faceBold
	case fs.italicBase:
		return faceItalic
	}
	return faceRegular
}

// boxFace выбирает начертание для псевдографики (U+2500..U+259F): у него
// em-бокс совпадает с клеткой, поэтому штрихи смыкаются без щелей.
func (fs *fontSet) boxFace(r rune, bold, italic bool) font.Face {
	_, f := fs.pickFace(r, bold, italic, true)
	return f
}

// mainHasGlyph сообщает, есть ли руна в ОСНОВНОМ начертании (не в
// заглушке).
//
// Нужен для псевдографики: если символа в основном шрифте нет, его линии
// рисуются сами (box.go) - глиф заглушки (CJK/Nerd Font) не совпадает с
// сеткой и рвёт рамки.
func (fs *fontSet) mainHasGlyph(r rune, bold, italic bool) bool {
	bold, italic = fs.attrib(bold, italic)
	idx := faceRegular
	switch {
	case bold && italic:
		idx = faceBoldItalic
	case bold:
		idx = faceBold
	case italic:
		idx = faceItalic
	}
	f := fs.main[idx]
	return f != nil && f.hasGlyph(r)
}

// face выбирает начертание и шрифт для руны (с учётом заглушек).
func (fs *fontSet) face(r rune, bold, italic bool) font.Face {
	_, f := fs.pickFace(r, bold, italic, false)
	return f
}

// pickFace выбирает загруженное начертание и конкретный font.Face для
// руны (с учётом заглушек). box=true - предпочесть начертание
// псевдографики, если основной шрифт содержит такой символ.
//
// Загруженное начертание нужно для кэша масок глифов: маска живёт в
// начертании (замена шрифта даёт новый набор и новый кэш).
func (fs *fontSet) pickFace(r rune, bold, italic, box bool) (*loadedFace, font.Face) {
	bold, italic = fs.attrib(bold, italic)
	idx := faceRegular
	switch {
	case bold && italic:
		idx = faceBoldItalic
	case bold:
		idx = faceBold
	case italic:
		idx = faceItalic
	}
	main := fs.main[idx]
	if box && main != nil && main.box != nil && main.hasGlyph(r) {
		return main, main.box
	}
	if main == nil || main.hasGlyph(r) || r == ' ' {
		if main == nil {
			lf := fs.main[faceRegular]
			if lf == nil {
				return nil, nil
			}
			return lf, lf.face
		}
		return main, main.face
	}
	fs.mu.Lock()
	if v, ok := fs.cache[r]; ok {
		fs.mu.Unlock()
		if v == 0 {
			return main, main.face
		}
		lf := fs.fallback[v-1]
		return lf, lf.face
	}
	fs.mu.Unlock()

	for i, f := range fs.fallback {
		if f.hasGlyph(r) {
			fs.mu.Lock()
			fs.cache[r] = i + 1
			fs.mu.Unlock()
			return f, f.face
		}
	}
	fs.mu.Lock()
	fs.cache[r] = 0
	fs.mu.Unlock()
	return main, main.face
}

// findFontFile ищет файл шрифта: сначала через fontconfig (fc-match),
// затем перебором известных каталогов.
func findFontFile(family string, variant int) string {
	style := "Regular"
	switch variant {
	case faceBold:
		style = "Bold"
	case faceItalic:
		style = "Italic"
	case faceBoldItalic:
		style = "Bold Italic"
	}
	pattern := "monospace"
	if family != "" {
		pattern = family
	}
	if p := fcMatch(pattern + ":style=" + style); p != "" {
		return p
	}
	if family != "" {
		if p := fcMatch(family); p != "" {
			return p
		}
	}
	if variant == faceRegular {
		for _, name := range monospaceCandidates {
			if p := findFontFileExact(name); p != "" {
				return p
			}
		}
	}
	return ""
}

// fcMatchBin - программа fontconfig; переменная, а не константа, чтобы
// тесты подставляли свой скрипт и считали запуски.
var fcMatchBin = "fc-match"

// Кэш результатов поиска шрифтов.
//
// Первый вызов обходит каталоги и запускает fc-match (внешний процесс,
// ~30 мс); повторять это для каждой новой вкладки/плитки бессмысленно -
// ответ в пределах сеанса не меняется (новый установленный шрифт
// подхватится после перезапуска, как у большинства терминалов).
// CT-0037: раньше каждый NewTerminal стоил ~200 мс.
var (
	fcMatchCache  sync.Map // pattern -> path ("" - не найден)
	fontFileCache sync.Map // имя файла -> path ("" - не найден)
)

// fcMatch спрашивает fontconfig о файле шрифта (с кэшем по шаблону).
func fcMatch(pattern string) string {
	if v, ok := fcMatchCache.Load(pattern); ok {
		return v.(string)
	}
	p := fcMatchRun(pattern)
	fcMatchCache.Store(pattern, p)
	return p
}

// fcMatchRun - один запрос к fontconfig без кэша.
func fcMatchRun(pattern string) string {
	path, err := exec.LookPath(fcMatchBin)
	if err != nil {
		return ""
	}
	out, err := exec.Command(path, "-f", "%{file}", pattern).Output()
	if err != nil {
		return ""
	}
	p := strings.TrimSpace(string(out))
	if p == "" {
		return ""
	}
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

// findFontFileExact ищет файл по имени в системных каталогах шрифтов.
// Результат (в том числе «не найден») кэшируется: обход каталогов на
// каждый запрос был заметной частью старта и открытия вкладки (CT-0037).
func findFontFileExact(name string) string {
	if v, ok := fontFileCache.Load(name); ok {
		return v.(string)
	}
	p := findFontFileWalk(name)
	fontFileCache.Store(name, p)
	return p
}

// findFontFileWalk - поиск файла шрифта обходом каталогов без кэша.
func findFontFileWalk(name string) string {
	for _, dir := range systemFontDirs {
		dir = expandHome(dir)
		found := ""
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil //nolint:nilerr // недоступный каталог не мешает поиску
			}
			if d.IsDir() {
				return nil
			}
			if strings.EqualFold(d.Name(), name) {
				found = path
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

// expandHome разворачивает префикс "~/" в домашний каталог.
func expandHome(p string) string {
	if !strings.HasPrefix(p, "~") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, strings.TrimPrefix(p, "~"))
}

// EOF: "fonts.go"
