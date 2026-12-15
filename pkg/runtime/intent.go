package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"reflect"
	"strconv"
)

// RegisterFlowIntent adds a generated function to ClientScript and returns its ID for the HTML.
func RegisterFlowIntent(js string) string {
	sum := sha256.Sum256([]byte(js))
	id := hex.EncodeToString(sum[:12])
	c := &clientComponents
	c.Lock()
	defer c.Unlock()
	if c.intents == nil {
		c.intents = make(map[string]string)
	}
	if _, exists := c.intents[id]; !exists {
		c.intents[id] = js
		c.script = ""
	}
	return id
}

// WriteFlowBinding writes the attribute that links a handler to the text it updates.
// An unsupported field or map key leaves the update to the server.
func WriteFlowBinding(w io.Writer, attr string, handle any, field string, index any, fn, kind string) error {
	src, ok := handle.(interface{ FlowIntentSource() (uint64, reflect.Type) })
	if !ok {
		return nil
	}
	id, t := src.FlowIntentSource()
	if id == 0 || t == nil {
		return nil
	}
	if field != "" {
		if t.Kind() != reflect.Struct {
			return nil
		}
		f, ok := t.FieldByName(field)
		if !ok || !f.IsExported() || len(f.Index) != 1 {
			return nil
		}
		t = f.Type
	}
	key := strconv.FormatUint(id, 10) + "." + field
	if index != nil {
		s, ok := index.(string)
		if !ok || t.Kind() != reflect.Map || t.Key() != reflect.TypeFor[string]() {
			return nil
		}
		t = t.Elem()
		hash := sha256.Sum256([]byte(s))
		key += "." + hex.EncodeToString(hash[:12])
	}
	if t != reflect.TypeFor[int]() && t != reflect.TypeFor[string]() && t != reflect.TypeFor[bool]() {
		return nil
	}
	if fn != "" {
		if kind != t.Name() {
			return nil
		}
		key = fn + " " + key
	}
	return WriteAttr(w, attr, key)
}
