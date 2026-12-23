package storage

import (
	"encoding/base64"
	"io/fs"
	"syscall/js"

	"github.com/gravitton/engine/save"
	"github.com/gravitton/errors"
)

// read returns the decoder of the save kept under the key of the name, its bytes kept in base64,
// since the local storage keeps strings.
func (s Store) read(name string) (decoder *save.Decoder, err error) {
	defer s.catch(&err)

	items, err := s.localStorage()
	if err != nil {
		return nil, err
	}
	item := items.Call("getItem", s.key(name))
	if item.IsNull() {
		return nil, errors.Wrap(fs.ErrNotExist)
	}

	data, err := base64.StdEncoding.DecodeString(item.String())
	if err != nil {
		return nil, errors.Wrap(save.ErrNotSave).WithField("reason", "not base64").WithCause(err)
	}

	return save.NewDecoder(data)
}

// write keeps the save under the key of the name, its bytes in base64.
func (s Store) write(name string, encoder *save.Encoder) (err error) {
	defer s.catch(&err)

	items, err := s.localStorage()
	if err != nil {
		return err
	}
	data, _ := encoder.AppendBinary(nil)
	items.Call("setItem", s.key(name), base64.StdEncoding.EncodeToString(data))

	return nil
}

// delete removes the key of the name, where there is one.
func (s Store) delete(name string) (err error) {
	defer s.catch(&err)

	items, err := s.localStorage()
	if err != nil {
		return err
	}
	items.Call("removeItem", s.key(name))

	return nil
}

// localStorage returns the local storage of the page, and ErrNoStorage for a page of none. It reads
// it through a call, whose exception is a panic catch recovers, since one thrown to js.Value.Get, as
// by a page that may not use its storage, ends the program.
func (s Store) localStorage() (js.Value, error) {
	items := js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
	if items.IsUndefined() || items.IsNull() {
		return js.Value{}, errors.Wrap(ErrNoStorage)
	}

	return items, nil
}

// key returns the key the save of the name is kept under: the place, a slash and the name.
func (s Store) key(name string) string {
	return s.place + "/" + name
}

// catch turns a panic of the local storage into the error of the call: an exception it throws, one
// full or one the page may not use, or a local storage that is not an object. Each is an error of
// syscall/js.
func (s Store) catch(err *error) {
	recovered := recover()
	if recovered == nil {
		return
	}

	*err = errors.Wrap(recovered.(error))
}
