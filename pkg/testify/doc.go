// File: "doc.go"

// Package testify - локальная замена github.com/stretchr/testify для
// тестов проекта. Внешняя зависимость testify НЕ используется; вместо
// неё - подпакеты assert и require, реализованные на стандартном testing.
//
// Импорт:
//
//	import (
//		"github.com/azorg/cterm/pkg/testify/assert"
//		"github.com/azorg/cterm/pkg/testify/require"
//	)
//
// Покрыты основные функции (Equal/NotEqual/NoError/Error/Len/IsType/...),
// достаточные для тестов проекта (в т.ч. для форка forked/github.com/pkg/sftp).
package testify

// EOF: "doc.go"
