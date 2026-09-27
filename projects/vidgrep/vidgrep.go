// ///////////////////////////////////////
// vidgrep.go - Video selector
// Mike Schilli, 2026 (m@perlmeister.com)
// ///////////////////////////////////////
package main

import (
  "bufio"
  "flag"
  "fmt"
  "os"
  "path/filepath"
  "strings"

  "fyne.io/fyne/v2"
  "fyne.io/fyne/v2/app"
  "fyne.io/fyne/v2/container"
  "fyne.io/fyne/v2/widget"
)

const VERSION = "0.0.1"

func readInput(paths []string) []*Tile {
  if len(paths) == 0 {
    sc := bufio.NewScanner(os.Stdin)
    for sc.Scan() {
      paths = append(paths, sc.Text())
    }
  }

  var tiles []*Tile
  for _, p := range paths {
    if strings.ToLower(filepath.Ext(p)) == ".mov" {
      tiles = append(tiles, NewTile(p))
    }
  }
  return tiles
}

func main() {
  version := flag.Bool("version", false, "Print version and exit")
  flag.Parse()
  if *version {
    fmt.Println(VERSION)
    return
  }

  tiles := readInput(flag.Args())

  a := app.New()
  w := a.NewWindow("Select clips")

  cols := 4
  grid := container.NewGridWithColumns(cols)
  scroll := container.NewScroll(grid)

  for _, tile := range tiles {
    grid.Add(tile)
  }

  go updateGifs(tiles)

  done := widget.NewButton("Done", func() {
    w.Close()
  })

  w.SetContent(container.NewBorder(nil, done, nil, nil, scroll))
  w.Resize(fyne.NewSize(800, 600))

  w.Canvas().SetOnTypedKey(
    func(ev *fyne.KeyEvent) {
      key := string(ev.Name)
      switch key {
      case "Q":
        w.Close()
      }
    })

  w.ShowAndRun()

  for _, tile := range tiles {
    if tile.Selected {
      fmt.Println(tile.Path)
    }
  }
}
