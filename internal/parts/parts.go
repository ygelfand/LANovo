package parts

import (
	"bytes"
	_ "embed"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"text/template"

	"github.com/ygelfand/LANovo/internal/android/prop"
	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/layout"
)

//go:embed lanovod.rc
var initRC string

//go:embed mtk/libmtk_drvb.so
var mtkDrvb []byte

var rcTemplate = template.Must(template.New("lanovod.rc").Option("missingkey=error").Parse(initRC))

// native (payload.go) is nil when the helpers are not built in.
func embedded(name string) []byte {
	if native == nil {
		return nil
	}
	b, err := fs.ReadFile(native, "payload/"+name)
	if err != nil {
		return nil
	}
	return b
}

// One lanovod carries every board's helpers, each built for the board's NativeAPI.
func helper(api int, name string) []byte { return embedded(fmt.Sprintf("api%d/%s", api, name)) }

type Part struct {
	Name     string
	Path     string
	Mode     os.FileMode
	Services []string
	SoC      board.SoC
	Boot     bool

	data []byte
}

func (p Part) Data() []byte { return p.data }

func Speech() []byte { return helper(board.Current().NativeAPI, "lanovo-asr") }

func Pryon() []byte { return helper(board.Current().NativeAPI, "lanovo-pryon") }

func AirPlay() []byte { return helper(board.Current().NativeAPI, "lanovo-airplay") }

func (p Part) For(soc board.SoC) bool { return p.SoC == "" || p.SoC == soc }

func (p Part) at(path string) Part {
	p.Path = path
	return p
}

func (p Part) with(data []byte) Part {
	p.data = data
	return p
}

var (
	Lanovod = Part{
		Name:     "lanovod",
		Mode:     0o755,
		Services: []string{layout.Service},
	}
	InitRC  = Part{Name: "service", Mode: 0o644, Boot: true}
	Surface = Part{Name: "helper", Mode: 0o755, Services: []string{layout.SurfaceService}}
	CamShim = Part{
		Name: "camera preload",
		Mode: 0o644,
		Services: []string{
			layout.CameraHALService,
			layout.CameraServerService,
			layout.CameraService,
		},
	}
	Camera  = Part{Name: "camera helper", Mode: 0o755, Services: []string{layout.CameraService}}
	MTKDrvb = Part{Name: "video codec driver", Mode: 0o644, SoC: board.MediaTek, data: mtkDrvb}

	// The preload the API-28 surface helper needs on Android 10.
	Shim = Part{
		Name:     "surface preload",
		Mode:     0o644,
		Services: []string{layout.SurfaceService},
	}
)

type rcData struct {
	layout.Paths
	HasCamera bool
}

func RC(p layout.Paths, hasCamera bool) ([]byte, error) {
	var b bytes.Buffer
	if err := rcTemplate.Execute(&b, rcData{Paths: p, HasCamera: hasCamera}); err != nil {
		return nil, fmt.Errorf("parts: rendering %s: %w", rcTemplate.Name(), err)
	}
	return b.Bytes(), nil
}

// A board with its root off /system has its service definition put in place
// by the installer: in its boot image, or on /system.
func Carried(b board.Board) ([]Part, error) {
	p := b.Paths()
	carried := []Part{Surface.at(p.Surface).with(helper(b.NativeAPI, "lanovo-surface"))}
	if p.MTKDrvb != "" {
		carried = append(carried, MTKDrvb.at(p.MTKDrvb))
	}
	if b.HasCamera() {
		carried = append(carried,
			CamShim.at(p.CamShim).with(helper(b.NativeAPI, "liblanovo-camshim.so")),
			Camera.at(p.Camera).with(helper(b.NativeAPI, "lanovo-camera")))
	}
	if p.Shim != "" {
		carried = append(carried, Shim.at(p.Shim).with(embedded("liblanovo-shim.so")))
	}
	if !p.OnSystem() {
		return carried, nil
	}
	rc, err := RC(p, b.HasCamera())
	if err != nil {
		return nil, err
	}
	rcPart := InitRC.at(p.InitRC)
	rcPart.data = rc
	return append([]Part{rcPart}, carried...), nil
}

func Ensure() (rebootPending bool) {
	b := board.Current()
	paths := b.Paths()
	carried, err := Carried(b)
	if err != nil {
		slog.Error("listing parts failed", "err", err)
		return false
	}

	var stale []Part
	for _, p := range carried {
		if len(p.data) == 0 || !p.For(b.SoC) {
			continue
		}
		if have, err := os.ReadFile(p.Path); err == nil && bytes.Equal(have, p.data) {
			continue
		}
		stale = append(stale, p)
	}
	if len(stale) == 0 {
		return false
	}

	restore, err := Writable(paths)
	if err != nil {
		slog.Error("remounting to update parts failed", "err", err)
		return false
	}
	defer func() {
		if err := restore(); err != nil {
			slog.Error("remounting read-only failed", "err", err)
		}
	}()

	for _, p := range stale {
		if err := Replace(p.Path, p.data, p.Mode, paths.Binary); err != nil {
			slog.Error("updating a part failed", "part", p.Name, "path", p.Path, "err", err)
			continue
		}
		slog.Info("part updated", "part", p.Name, "path", p.Path)
		for _, svc := range p.Services {
			act := prop.Start
			if state, _ := prop.Local.Getprop(prop.ServiceState(svc)); state == "running" {
				act = prop.Restart
			}
			if err := act(prop.Local, svc); err != nil {
				slog.Error("starting a service failed", "service", svc, "err", err)
			}
		}
		rebootPending = rebootPending || p.Boot
	}
	return rebootPending
}

func Replace(path string, data []byte, mode os.FileMode, labelFrom string) error {
	if err := makeDir(filepath.Dir(path)); err != nil {
		return err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := CopyLabel(labelFrom, tmp); err != nil {
		slog.Warn("labelling failed", "path", tmp, "err", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("parts: replacing %s: %w", path, err)
	}
	return nil
}

func makeDir(dir string) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.Chmod(dir, 0o755)
}
