package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/mrgrenier/GuitarScales/chord"
	"github.com/mrgrenier/GuitarScales/diagram"
	"github.com/mrgrenier/GuitarScales/note"
	"github.com/mrgrenier/GuitarScales/scale"
)

func main() {

	root := note.Note{Name: "A", Alternate: note.SHARP}

	scale := scale.NewScale(root)
	scale_names := scale.ScaleNames()
	for _, scaleName := range scale_names {
		inter := scale.ScaleInterval(scaleName)
		scaleNotes := scale.GetScaleNotes(scaleName)

		fretdiagram := diagram.NewFretBoard()
		fretdiagram.DrawDiagram()
		fretdiagram.ColorScale(inter)
		fretdiagram.DrawTitle(scaleName, scaleNotes, 40, 100)
		fretdiagram.SaveScaleDiagram("./output/guitar/" + scaleName + ".png")

		bassdiagram := diagram.NewBassDiagram()
		bassdiagram.DrawDiagram()
		bassdiagram.ColorScale(inter)
		bassdiagram.DrawTitle(scaleName, scaleNotes, 40, 100)
		bassdiagram.SaveScaleDiagram("./output/bass/" + scaleName + ".png")

		pianodiagram := diagram.NewPianoDiagram()
		pianodiagram.DrawDiagram()
		pianodiagram.ColorScale(inter)
		pianodiagram.DrawTitle(scaleName, scaleNotes, 40, 50)
		pianodiagram.SaveScaleDiagram("./output/piano/" + scaleName + ".png")

	}

	guitar := diagram.NewFretBoard()
	if err := guitar.TilePNGsToPDF("./output/guitar/", "./output/guitar_scales.pdf"); err != nil {
		log.Fatal(err)
	}
	bass := diagram.NewFretBoard()
	if err := bass.TilePNGsToPDF("./output/bass/", "./output/bass_scales.pdf"); err != nil {
		log.Fatal(err)
	}

	piano := diagram.NewPianoDiagram()
	if err := piano.TilePNGsToPDF("./output/piano/", "./output/piano_scales.pdf"); err != nil {
		log.Fatal(err)
	}

	// Show chords in the scale the user picks

	scaleName := promptScaleName(scale_names, "ionian")
	interval := scale.IntervalOffset()

	s := scale.ScaleInterval(scaleName)
	inverse_lk := interval.GetInverse()
	offset_lk := interval.GetOffset()

	// f(x) = (x -2 +12) mod 12
	var modes map[string][]string
	modes = make(map[string][]string)
	//build chords
	for idx, j := range s {
		mode_name := fmt.Sprintf("%d", idx+1)
		for _, k := range s {
			// fmt.Printf("%s %d-%d %d %v\n", j, offset_lk[k], offset_lk[j], (offset_lk[k]-offset_lk[j]+12)%12, inverse_lk[(offset_lk[k]-offset_lk[j]+12)%12])
			modes[mode_name] = append(modes[mode_name], inverse_lk[(offset_lk[k]-offset_lk[j]+12)%12]...)
		}
	}
	chords := chord.NewChord(root)
	for idx, i := range s {
		n := scale.ShowNoteAt(i)
		mode_name := fmt.Sprintf("%d", idx+1)

		t, _ := chords.GetChordNames(n, modes[mode_name])
		for _, chordName := range t {
			fmt.Printf("%s %s\n", n.Name, chordName)
		}
	}

}

// promptScaleName lists the available scales and asks the user to pick one,
// either by number or by name. An empty answer selects defaultName.
func promptScaleName(names []string, defaultName string) string {
	const columns = 3
	rows := (len(names) + columns - 1) / columns

	fmt.Println("Available scales:")
	for row := 0; row < rows; row++ {
		for col := 0; col < columns; col++ {
			if idx := col*rows + row; idx < len(names) {
				fmt.Printf("  %3d) %-24s", idx+1, names[idx])
			}
		}
		fmt.Println()
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("Choose a scale [%s]: ", defaultName)
		line, err := reader.ReadString('\n')
		answer := strings.TrimSpace(line)
		if answer == "" {
			if err != nil {
				fmt.Println()
			}
			return defaultName
		}

		if n, convErr := strconv.Atoi(answer); convErr == nil {
			if n >= 1 && n <= len(names) {
				return names[n-1]
			}
			fmt.Printf("Please enter a number between 1 and %d.\n", len(names))
			continue
		}

		for _, name := range names {
			if strings.EqualFold(name, answer) {
				return name
			}
		}
		fmt.Printf("Unknown scale %q — enter a number or one of the names listed above.\n", answer)

		if err != nil {
			return defaultName
		}
	}
}

func indexOfString(slice []string, target string) int {
	for i, s := range slice {
		if s == target {
			return i
		}
	}
	return -1
}

func rotateLeftStrings(s []string, k int) []string {
	if len(s) == 0 {
		return s
	}
	k %= len(s)
	return append(s[k:], s[:k]...)
}

func rotateRightStrings(s []string, k int) []string {
	if len(s) == 0 {
		return s
	}
	k %= len(s)
	return append(s[len(s)-k:], s[:len(s)-k]...)
}
