package renderer

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestInspect(t *testing.T) {
	for _, s := range []string{"# test\r\nclient.graphics.graphics_api=OPENGL\r\nother=7\r\n", "\xef\xbb\xbfclient.graphics.graphics_api = OpenGL  \nother=abc", "client.graphics.graphics_api=OPENGL"} {
		m, b, e := Inspect([]byte(s))
		if e != nil || m != "OpenGL" {
			t.Fatal(m, e)
		}
		want := bytes.ReplaceAll(bytes.ReplaceAll([]byte(s), []byte("OPENGL"), []byte("ANGLE")), []byte("OpenGL"), []byte("ANGLE"))
		if !bytes.Equal(b, want) {
			t.Fatalf("got %q want %q", b, want)
		}
	}
	for _, s := range []string{"other=OPENGL", "client.graphics.graphics_api=VULKAN", "client.graphics.graphics_api=OPENGL\nclient.graphics.graphics_api=ANGLE", "client.graphics.graphics_api:OPENGL\nclient.graphics.graphics_api=ANGLE", "other=abc\\\nclient.graphics.graphics_api=OPENGL"} {
		if _, _, e := Inspect([]byte(s)); e == nil {
			t.Fatal("accepted", s)
		}
	}
}
func TestSwitch(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "main.properties")
	old := []byte("other=abc\r\nclient.graphics.graphics_api=OPENGL\r\n")
	os.WriteFile(p, old, 0600)
	if _, e := Switch(p, []byte("stale")); e == nil {
		t.Fatal("stale accepted")
	}
	b, e := Switch(p, old)
	if e != nil {
		t.Fatal(e)
	}
	saved, _ := os.ReadFile(b)
	if !bytes.Equal(saved, old) {
		t.Fatal("bad backup")
	}
	newData, _ := os.ReadFile(p)
	if m, _, e := Inspect(newData); m != "ANGLE" || e != nil {
		t.Fatal(m, e)
	}
	b, e = Switch(p, newData)
	if b != "" || e != nil {
		t.Fatal(b, e)
	}
}
func TestResolve(t *testing.T) {
	d := t.TempDir()
	g := filepath.Join(d, "PokeMMO.exe")
	if _, e := Resolve(g, ""); e == nil {
		t.Fatal("missing accepted")
	}
	os.Mkdir(filepath.Join(d, "config"), 0700)
	p := filepath.Join(d, "config", "main.properties")
	os.WriteFile(p, []byte("x"), 0600)
	if a, e := Resolve(g, ""); a != p || e != nil {
		t.Fatal(a, e)
	}
}
