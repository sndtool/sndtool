#!/bin/bash
# Build a demo music library of silent, tagged MP3s (public-domain classical
# works) for screenshots. Usage: make-demo-library.sh <dir>
#
# Files are 44.1 kHz so mpv and the scanner read them like real music; at
# 8 kHz the durations come out wrong.
set -euo pipefail

DIR=${1:?usage: $0 <dir>}
mkdir -p "$DIR"
cd "$DIR"

gen() { # artist album year genre title...
	local artist=$1 album=$2 year=$3 genre=$4 n=1
	shift 4
	mkdir -p "$artist/$album"
	for t in "$@"; do
		local f
		f="$artist/$album/$(printf %02d $n) - ${t//\//-}.mp3"
		if [ ! -f "$f" ]; then
			ffmpeg -nostdin -loglevel error -f lavfi -t $((150 + RANDOM % 240)) \
				-i anullsrc=r=44100:cl=mono -b:a 32k -id3v2_version 3 \
				-metadata artist="$artist" -metadata album="$album" \
				-metadata title="$t" -metadata date="$year" \
				-metadata genre="$genre" -metadata track="$n" "$f"
		fi
		n=$((n + 1))
	done
}

gen "Johann Sebastian Bach" "Cello Suites" 1720 Baroque \
	"Suite No. 1: I. Prelude" "Suite No. 1: II. Allemande" \
	"Suite No. 1: III. Courante" "Suite No. 1: IV. Sarabande"
gen "Wolfgang Amadeus Mozart" "Piano Concertos Nos. 20 & 21" 1785 Classical \
	"Piano Concerto No. 20: I. Allegro" "Piano Concerto No. 20: II. Romance" \
	"Piano Concerto No. 21: II. Andante"
gen "Ludwig van Beethoven" "Violin Sonatas" 1803 Classical \
	"Sonata No. 5 \"Spring\": I. Allegro" "Sonata No. 9 \"Kreutzer\": I. Adagio sostenuto"
gen "Claude Debussy" "Suite bergamasque" 1905 Impressionist \
	"Prélude" "Menuet" "Clair de lune" "Passepied"
gen "Erik Satie" "Gymnopédies" 1888 Impressionist \
	"Gymnopédie No. 1" "Gymnopédie No. 2" "Gymnopédie No. 3"
gen "Edvard Grieg" "Peer Gynt Suite No. 1" 1875 Romantic \
	"Morning Mood" "Åse's Death" "Anitra's Dance" "In the Hall of the Mountain King"
gen "Gustav Holst" "The Planets" 1916 Romantic \
	"Mars, the Bringer of War" "Venus, the Bringer of Peace" \
	"Mercury, the Winged Messenger" "Jupiter, the Bringer of Jollity"
gen "Johannes Brahms" "A German Requiem" 1868 Romantic \
	"Selig sind, die da Leid tragen" "Denn alles Fleisch, es ist wie Gras" \
	"Wie lieblich sind deine Wohnungen"
gen "Antonín Dvořák" "Symphony No. 9 \"From the New World\"" 1893 Romantic \
	"I. Adagio – Allegro molto" "II. Largo" "III. Scherzo: Molto vivace" \
	"IV. Allegro con fuoco"
gen "Frederick Delius" "Florida Suite" 1887 Romantic \
	"Daybreak" "By the River" "Sunset" "At Night"

echo "demo library: $(find . -name '*.mp3' | wc -l) tracks in $DIR"
