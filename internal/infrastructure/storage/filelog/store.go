package filelog

import (
	"bufio"
	"encoding/binary"
	"os"
	"sync"
)

var (
	enc = binary.BigEndian
)

const (
	lenWidth = 8
)

type store struct {
	*os.File
	mu   sync.Mutex
	buf  *bufio.Writer
	size uint64
}

func newStore(f *os.File) (*store, error) {
	fi, err := os.Stat(f.Name())
	if err != nil {
		return nil, err
	}
	size := uint64(fi.Size())
	return &store{
		File: f,
		size: size,
		buf:  bufio.NewWriter(f),
	}, nil
}

// Append добавляет запись и возвращает её полный размер и смещение заголовка.
func (s *store) Append(p []byte) (n uint64, pos uint64, err error) {
	// Общая блокировка не даёт другому Append или Read вмешаться в запись.
	s.mu.Lock()
	defer s.mu.Unlock()
	pos = s.size
	// Длина данных хранится в 8 байтах (64 бита) как uint64.
	// BigEndian помещает старший байт первым. Для длины 5 это 00 00 00 00 00 00 00 05.
	if err := binary.Write(s.buf, enc, uint64(len(p))); err != nil {
		return 0, 0, err
	}
	// Write может оставить данные в буфере даже при успехе.
	// Буферизация позволяет записывать несколько небольших записей за один сброс.
	w, err := s.buf.Write(p)
	if err != nil {
		return 0, 0, err
	}
	w += lenWidth // Полный размер записи включает заголовок и данные.
	s.size += uint64(w)
	return uint64(w), pos, nil
}

// Read читает данные записи, заголовок которой начинается по смещению pos.
func (s *store) Read(pos uint64) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// ReadAt читает напрямую из файла. Flush передаёт туда накопленные байты,
	// иначе свежая запись может оставаться в буфере и ReadAt вернёт EOF.
	if err := s.buf.Flush(); err != nil {
		return nil, err
	}
	size := make([]byte, lenWidth)
	if _, err := s.File.ReadAt(size, int64(pos)); err != nil {
		return nil, err
	}
	// Декодируем длину в том же порядке байтов и читаем данные сразу за заголовком.
	b := make([]byte, enc.Uint64(size))
	if _, err := s.File.ReadAt(b, int64(pos+lenWidth)); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *store) ReadAt(p []byte, off int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.buf.Flush(); err != nil {
		return 0, err
	}
	return s.File.ReadAt(p, off)
}

func (s *store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.buf.Flush()
	if err != nil {
		return err
	}
	return s.File.Close()
}
