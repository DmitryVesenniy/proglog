package filelog

import (
	"io"
	"os"

	"github.com/tysonmote/gommap"
)

var (
	offWidth uint64 = 4
	posWidth uint64 = 8
	entWidth        = offWidth + posWidth
)

type index struct {
	file *os.File
	mmap gommap.MMap
	size uint64
}

// newIndex сохраняет текущий размер индекса и отображает файл в память.
func newIndex(f *os.File, c Config) (*index, error) {
	idx := &index{
		file: f,
	}
	fi, err := os.Stat(f.Name())
	if err != nil {
		return nil, err
	}
	idx.size = uint64(fi.Size())
	// Truncate задаёт размер файла до отображения. Добавленные байты читаются
	// как нули. Если файл больше заданного размера, его хвост отбрасывается.
	if err = os.Truncate(
		f.Name(), int64(c.Segment.MaxIndexBytes),
	); err != nil {
		return nil, err
	}
	// Map отображает файл как срез байтов. ОС подгружает страницы по мере
	// обращения, поэтому файл может быть больше доступной RAM. Частый доступ
	// к страницам, которые не помещаются в RAM, может замедлиться из-за подгрузок.
	// К уже загруженным записям можно обращаться по смещению без отдельного
	// вызова ReadAt и копирования данных в буфер.
	if idx.mmap, err = gommap.Map(
		idx.file.Fd(),
		gommap.PROT_READ|gommap.PROT_WRITE, // Разрешаем чтение и запись через срез.
		gommap.MAP_SHARED,                  // Изменения видны в общих отображениях и записываются в файл.
	); err != nil {
		return nil, err
	}
	return idx, nil
}

// Close синхронизирует данные, обрезает файл и закрывает файловый дескриптор.
// При первой ошибке метод сразу возвращает её.
func (i *index) Close() error {
	// MS_SYNC ждёт завершения синхронизации изменений, сделанных через mmap.
	if err := i.mmap.Sync(gommap.MS_SYNC); err != nil {
		return err
	}
	// Синхронизируем файл до изменения его размера.
	if err := i.file.Sync(); err != nil {
		return err
	}
	// Оставляем только использованные байты индекса.
	if err := i.file.Truncate(int64(i.size)); err != nil {
		return err
	}
	// Отображение остаётся активным. Его освобождают отдельным вызовом UnsafeUnmap.
	return i.file.Close()
}

func (i *index) Read(in int64) (out uint32, pos uint64, err error) {
	if i.size == 0 {
		return 0, 0, io.EOF
	}

	if in == -1 {
		out = uint32((i.size / entWidth) - 1)
	} else {
		out = uint32(in)
	}

	pos = uint64(out) * entWidth
	if i.size < pos+entWidth {
		return 0, 0, io.EOF
	}
	out = enc.Uint32(i.mmap[pos : pos+offWidth])
	pos = enc.Uint64(i.mmap[pos+offWidth : pos+entWidth])
	return out, pos, nil
}

func (i *index) Write(off uint32, pos uint64) error {
	if uint64(len(i.mmap)) < i.size+entWidth {
		return io.EOF
	}
	enc.PutUint32(i.mmap[i.size:i.size+offWidth], off)
	enc.PutUint64(i.mmap[i.size+offWidth:i.size+entWidth], pos)
	i.size += uint64(entWidth)
	return nil
}

func (i *index) Name() string {
	return i.file.Name()
}
