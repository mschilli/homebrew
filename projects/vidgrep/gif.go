// ///////////////////////////////////////
// gif.go - Animated Gifs generation
// Mike Schilli, 2026 (m@perlmeister.com)
// ///////////////////////////////////////
package main

import (
  "bytes"
  "fmt"
  "log"
  "os"
  "os/exec"
  "path/filepath"
  "sync"

  "fyne.io/fyne/v2/storage"
  xwidget "fyne.io/x/fyne/widget"
)

func updateGifs(tiles []*Tile) {
  var mu sync.Mutex

  sem := make(chan struct{}, 4)

  for i, tile := range tiles {
    i, tile := i, tile // shadow

    go func() {
      sem <- struct{}{}
      defer func() { <-sem }()

      tmp := filepath.Join(os.TempDir(), fmt.Sprintf("preview_%d.gif", i))
      if err := generateGif(tile.Path, tmp); err != nil {
        log.Println(err)
        return
      }

      g, err := xwidget.NewAnimatedGif(storage.NewFileURI(tmp))
      if err != nil {
        log.Println(err)
        return
      }
      g.Start()

      mu.Lock()
      tile.Update(g)
      mu.Unlock()
    }()
  }
}

func generateGif(in, out string) error {
  cmd := exec.Command("ffmpeg",
    "-y",
    "-i", in,
    "-ss", "3",
    "-t", "3",
    "-vf", "fps=10,scale=200:-1:flags=lanczos",
    out,
  )
  var stderr bytes.Buffer
  cmd.Stderr = &stderr
  err := cmd.Run()
  if err != nil {
    return fmt.Errorf("%v: %s", err, stderr.String())
  }
  return nil
}
