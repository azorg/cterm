package expandhome // import "github.com/azorg/cterm/pkg/expandhome"

expandhome реализует единственную функцию ExpandHome которая заменяет ведущую
тильду файлового пути ~ на реальный домашний каталог.

FUNCTIONS

func ExpandHome(path string) (string, error)
    ExpandHome заменяет ведущую тильду файлового пути ~ на реальный домашний
    каталог пользователя/сервиса

func MustExpandHome(path string) string
    MustExpandHome заменяет ведущую тильду файлового пути ~ на реальный домашний
    каталог пользователя/сервиса. В случае ошибки возвращается путь как есть.

