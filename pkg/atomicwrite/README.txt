package atomicwrite // import "github.com/azorg/cterm/pkg/atomicwrite"

atomicwrite - это микропакет для атомарного сохранения файла

FUNCTIONS

func AtomicWrite(filename string, data []byte, perm os.FileMode) error
    AtomicWrite производит атомарное сохранение файла

        filename - имя файла
        data - данные
        perm - заданные права доступа

