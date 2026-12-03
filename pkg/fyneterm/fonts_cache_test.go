// File: "fonts_cache_test.go"

package fyneterm

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/image/font/gofont/gomono"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// resetFontCaches очищает кэши поиска шрифтов: тесты подменяют fc-match и
// каталоги, и накопленные ответы могли бы их «перебить».
func resetFontCaches(t *testing.T) {
	t.Helper()
	fcMatchCache.Range(func(k, _ any) bool { fcMatchCache.Delete(k); return true })
	fontFileCache.Range(func(k, _ any) bool { fontFileCache.Delete(k); return true })
	t.Cleanup(func() {
		fcMatchCache.Range(func(k, _ any) bool { fcMatchCache.Delete(k); return true })
		fontFileCache.Range(func(k, _ any) bool { fontFileCache.Delete(k); return true })
	})
}

// fakeFcMatch создаёт подставной fc-match: он пишет строку в журнал и
// печатает FAKE_FCMATCH_OUT. Возвращает путь к скрипту и журнал вызовов.
func fakeFcMatch(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "fc-match")
	log := filepath.Join(dir, "calls.log")
	body := "#!/bin/sh\necho x >> \"$FAKE_FCMATCH_LOG\"\n" +
		"printf '%s' \"$FAKE_FCMATCH_OUT\"\n"
	require.NoError(t, os.WriteFile(script, []byte(body), 0o755))

	old := fcMatchBin
	fcMatchBin = script
	t.Cleanup(func() { fcMatchBin = old })
	t.Setenv("FAKE_FCMATCH_LOG", log)
	return script, log
}

// callsIn считает запуски подставного fc-match.
func callsIn(t *testing.T, log string) int {
	t.Helper()
	b, err := os.ReadFile(log)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		require.NoError(t, err)
	}
	return strings.Count(string(b), "x")
}

// Test_FontMatchCache_Hit - ответ fc-match кэшируется по шаблону:
// повторный запрос не запускает внешний процесс (CT-0037: раньше каждая
// новая вкладка стоила четыре запуска fc-match).
func Test_FontMatchCache_Hit(t *testing.T) {
	resetFontCaches(t)
	_, log := fakeFcMatch(t)

	font := filepath.Join(t.TempDir(), "fake.ttf")
	require.NoError(t, os.WriteFile(font, []byte("x"), 0o644))
	t.Setenv("FAKE_FCMATCH_OUT", font)

	first := fcMatch("TestFamily:style=Regular")
	second := fcMatch("TestFamily:style=Regular")
	require.Equal(t, font, first)
	require.Equal(t, first, second, "кэш отдаёт тот же путь")
	require.Equal(t, 1, callsIn(t, log), "второй запрос - из кэша")

	// Другой шаблон - отдельный запуск (и отдельная запись кэша).
	require.Equal(t, font, fcMatch("TestFamily:style=Bold"))
	require.Equal(t, 2, callsIn(t, log))
}

// Test_FontMatchCache_NotFound - «не найден» тоже кэшируется: иначе
// обход каталогов и запуск fc-match повторялись бы на каждый запрос.
func Test_FontMatchCache_NotFound(t *testing.T) {
	resetFontCaches(t)
	_, log := fakeFcMatch(t)
	t.Setenv("FAKE_FCMATCH_OUT", filepath.Join(t.TempDir(), "nope.ttf"))

	require.Equal(t, "", fcMatch("TestFamily:style=Italic"))
	require.Equal(t, "", fcMatch("TestFamily:style=Italic"))
	require.Equal(t, 1, callsIn(t, log), "отрицательный ответ кэширован")
}

// Test_FindFontFileExact_Cache - путь, найденный обходом каталогов,
// кэшируется: повторный поиск не зависит от того, что каталог исчез.
func Test_FindFontFileExact_Cache(t *testing.T) {
	resetFontCaches(t)
	dir := t.TempDir()
	name := "CacheTestMono.ttf"
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))

	old := systemFontDirs
	systemFontDirs = []string{dir}
	t.Cleanup(func() { systemFontDirs = old })

	require.Equal(t, path, findFontFileExact(name))
	require.NoError(t, os.RemoveAll(dir))
	require.Equal(t, path, findFontFileExact(name),
		"повторный поиск берётся из кэша")
}

// Test_ResolveMainFontPaths_Parallel - все четыре начертания находятся
// параллельно, ни один вызов fc-match не теряется, а loadFontSet
// собирает рабочий набор шрифтов (CT-0037).
func Test_ResolveMainFontPaths_Parallel(t *testing.T) {
	resetFontCaches(t)
	_, log := fakeFcMatch(t)

	// Подставной fc-match всегда отдаёт один и тот же валидный TTF:
	// проверяется не выбор файла, а то, что все четыре запроса ушли.
	font := filepath.Join(t.TempDir(), "gomono.ttf")
	require.NoError(t, os.WriteFile(font, gomono.TTF, 0o644))
	t.Setenv("FAKE_FCMATCH_OUT", font)

	cfg := FontConfig{Family: "ParallelTest", Size: 10}
	paths := resolveMainFontPaths(cfg)
	require.Equal(t, numFaces, callsIn(t, log), "четыре начертания")
	for i, p := range paths {
		require.Equal(t, font, p, "начертание %d", i)
	}

	fs, err := loadFontSet(cfg, 1)
	require.NoError(t, err)
	for i := 0; i < numFaces; i++ {
		require.NotNil(t, fs.main[i], "начертание %d загружено", i)
	}
	require.True(t, fs.cellW > 0 && fs.cellH > 0)
}

// Benchmark_NewTerminal - цена создания терминала (вкладки/плитки):
// после кэша шрифтов она не должна зависеть от запуска fc-match.
func Benchmark_NewTerminal(b *testing.B) {
	term, err := vt.New(80, 24)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := NewTerminal(Config{Terminal: term}); err != nil {
			b.Fatal(err)
		}
	}
}

// Test_FontCache_Concurrent - кэш безопасен при одновременном поиске
// шрифтов (несколько вкладок/плиток создаются в разных горутинах).
func Test_FontCache_Concurrent(t *testing.T) {
	resetFontCaches(t)
	var wg sync.WaitGroup
	paths := make([]string, 8)
	for i := range paths {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			paths[i] = findFontFile("monospace", faceRegular)
		}(i)
	}
	wg.Wait()
	for i := 1; i < len(paths); i++ {
		require.Equal(t, paths[0], paths[i], "результат не зависит от гонки")
	}
}
