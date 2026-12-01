// File: "diff.go"

package yconf

// Unified diff для --dry-run (P2.7): LCS по строкам, контекст 3
// строки, заголовки a/... и b/... как у git diff - привычно для CI.

import (
	"fmt"
	"strings"
)

// diffContext - число строк контекста вокруг изменений.
const diffContext = 3

// opKind - вид операции в diff.
type opKind uint8

const (
	opEqual opKind = iota
	opDelete
	opInsert
)

// diffOp - одна строка результата diff.
type diffOp struct {
	kind opKind
	line string
}

// lineDiff строит операции diff по LCS двух списков строк.
func lineDiff(a, b []string) []diffOp {
	n, m := len(a), len(b)
	// dp[i][j] - длина LCS для a[i:] и b[j:].
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
				continue
			}
			if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var ops []diffOp
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			ops = append(ops, diffOp{opEqual, a[i]})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			ops = append(ops, diffOp{opDelete, a[i]})
			i++
		default:
			ops = append(ops, diffOp{opInsert, b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, diffOp{opDelete, a[i]})
	}
	for ; j < m; j++ {
		ops = append(ops, diffOp{opInsert, b[j]})
	}
	return ops
}

// UnifiedDiff возвращает unified diff двух версий файла. Пустая
// строка - файлы совпадают. Имена в заголовках: a/<имя> и b/<имя>.
func UnifiedDiff(name string, oldData, newData []byte) string {
	oldLines := splitLines(oldData)
	newLines := splitLines(newData)
	ops := lineDiff(oldLines, newLines)
	changed := false
	for _, op := range ops {
		if op.kind != opEqual {
			changed = true
			break
		}
	}
	if !changed {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "--- a/%s\n+++ b/%s\n", name, name)
	// Хунки: группируем изменения с контекстом.
	i := 0
	for i < len(ops) {
		// Найти начало следующего изменения.
		for i < len(ops) && ops[i].kind == opEqual {
			i++
		}
		if i >= len(ops) {
			break
		}
		start := i - diffContext
		if start < 0 {
			start = 0
		}
		// Конец: последнее изменение в пределах 2*context.
		end := i
		gap := 0
		for j := i; j < len(ops); j++ {
			if ops[j].kind == opEqual {
				gap++
				if gap > 2*diffContext {
					break
				}
				continue
			}
			gap = 0
			end = j
		}
		hunkEnd := end + diffContext
		if hunkEnd >= len(ops) {
			hunkEnd = len(ops) - 1
		}
		// Номера строк в старой и новой версиях.
		oldStart, newStart := 1, 1
		for k := 0; k < start; k++ {
			switch ops[k].kind {
			case opEqual:
				oldStart++
				newStart++
			case opDelete:
				oldStart++
			case opInsert:
				newStart++
			}
		}
		oldCount, newCount := 0, 0
		for k := start; k <= hunkEnd; k++ {
			switch ops[k].kind {
			case opEqual:
				oldCount++
				newCount++
			case opDelete:
				oldCount++
			case opInsert:
				newCount++
			}
		}
		if oldCount == 0 {
			oldStart = 0
		}
		if newCount == 0 {
			newStart = 0
		}
		fmt.Fprintf(&b, "@@ -%d,%d +%d,%d @@\n", oldStart,
			oldCount, newStart, newCount)
		for k := start; k <= hunkEnd; k++ {
			switch ops[k].kind {
			case opEqual:
				b.WriteString(" " + ops[k].line + "\n")
			case opDelete:
				b.WriteString("-" + ops[k].line + "\n")
			case opInsert:
				b.WriteString("+" + ops[k].line + "\n")
			}
		}
		i = hunkEnd + 1
	}
	return b.String()
}

// splitLines режет данные на строки без завершающего перевода:
// diff не должен показывать служебный пустой «хвост».
func splitLines(data []byte) []string {
	text := string(data)
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// EOF: "diff.go"
