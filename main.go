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

	root := promptKey("A")

	scale := scale.NewScale(root)
	scale_names := scale.ScaleNames()
	scaleName := promptScaleName(scale_names, "ionian")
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
			chord_display_name := fmt.Sprintf("%s %s", n.Name, chordName)
			fmt.Printf("%s\n", chord_display_name)

			fretdiagram := diagram.NewFretBoard()
			fretdiagram.DrawDiagram()
			fretdiagram.ColorScale(chords.GetChordInterval(chordName))
			fretdiagram.DrawTitle(scaleName, chord_display_name, 40, 100)
			fretdiagram.SaveScaleDiagram("./output/guitar/chords/" + chord_display_name + ".png")

		}
	}

}

// keyChoices are the keys offered by promptKey. The note package stores every
// note under its sharp name, so the flat spellings share a Name with the sharp
// above them and differ only in Alternate.
var keyChoices = []note.Note{
	{Name: "A", Alternate: note.SHARP},
	{Name: "A#", Alternate: note.SHARP},
	{Name: "A#", Alternate: note.FLAT}, // Bb
	{Name: "B", Alternate: note.SHARP},
	{Name: "C", Alternate: note.SHARP},
	{Name: "C#", Alternate: note.SHARP},
	{Name: "C#", Alternate: note.FLAT}, // Db
	{Name: "D", Alternate: note.SHARP},
	{Name: "D#", Alternate: note.SHARP},
	{Name: "D#", Alternate: note.FLAT}, // Eb
	{Name: "E", Alternate: note.SHARP},
	{Name: "F", Alternate: note.SHARP},
	{Name: "F#", Alternate: note.SHARP},
	{Name: "F#", Alternate: note.FLAT}, // Gb
	{Name: "G", Alternate: note.SHARP},
	{Name: "G#", Alternate: note.SHARP},
	{Name: "G#", Alternate: note.FLAT}, // Ab
}

// promptKey lists the available keys and asks the user to pick one, either by
// number or by name. An empty answer selects defaultKey.
func promptKey(defaultKey string) note.Note {
	labels := make([]string, len(keyChoices))
	for i, key := range keyChoices {
		labels[i] = strings.TrimSpace(key.String())
	}

	fmt.Println("Available keys:")
	printInColumns(labels, 6, 8)

	fallback := keyChoices[0]
	if idx := indexOfString(labels, defaultKey); idx >= 0 {
		fallback = keyChoices[idx]
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("Choose a key [%s]: ", strings.TrimSpace(fallback.String()))
		line, err := reader.ReadString('\n')
		answer := strings.TrimSpace(line)
		if answer == "" {
			if err != nil {
				fmt.Println()
			}
			return fallback
		}

		if n, convErr := strconv.Atoi(answer); convErr == nil {
			if n >= 1 && n <= len(keyChoices) {
				return keyChoices[n-1]
			}
			fmt.Printf("Please enter a number between 1 and %d.\n", len(keyChoices))
			continue
		}

		for i, label := range labels {
			if strings.EqualFold(label, answer) {
				return keyChoices[i]
			}
		}
		fmt.Printf("Unknown key %q — enter a number or one of the names listed above.\n", answer)

		if err != nil {
			return fallback
		}
	}
}

// printInColumns lists items down each column, padding every entry to width.
func printInColumns(items []string, columns, width int) {
	rows := (len(items) + columns - 1) / columns
	for row := 0; row < rows; row++ {
		for col := 0; col < columns; col++ {
			if idx := col*rows + row; idx < len(items) {
				fmt.Printf("  %3d) %-*s", idx+1, width, items[idx])
			}
		}
		fmt.Println()
	}
}

// promptScaleName lists the available scales and asks the user to pick one,
// either by number or by name. An empty answer selects defaultName.
func promptScaleName(names []string, defaultName string) string {
	fmt.Println("Available scales:")
	printInColumns(names, 3, 24)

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
