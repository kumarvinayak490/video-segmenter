package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// --- Configuration ---
// segmentTime is the target duration for each video chunk in seconds.
// A common value for on-demand video is 6 to 10 seconds.
const segmentTime = 6
const outputDir = "video_out" // Directory to store the manifest and video segments.
// --- End Configuration ---

// prerequisiteCheck verifies that the ffmpeg command is available on the system.
func prerequisiteCheck() {
	_, err := exec.LookPath("ffmpeg")
	if err != nil {
		log.Println("CRITICAL: ffmpeg is not installed or not in your system's PATH.")
		log.Println("Please install ffmpeg to use this program.")
		log.Println("  - On macOS (using Homebrew): brew install ffmpeg")
		log.Println("  - On Debian/Ubuntu: sudo apt-get install ffmpeg")
		log.Println("  - On Windows: Download from https://ffmpeg.org/download.html and add to PATH.")
		os.Exit(1)
	}
	fmt.Println("✓ FFmpeg installation found.")
}

func main() {
	// 1. Check that FFmpeg is installed before doing anything else.
	prerequisiteCheck()

	// 2. Get the input video file from the command-line arguments.
	if len(os.Args) < 2 {
		log.Fatalf("Usage: go run video-segmenter.go <path_to_video_file>")
	}
	inputFile := os.Args[1]

	// Check if the input file exists.
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		log.Fatalf("Input file does not exist: %s", inputFile)
	}

	// 3. Create the output directory.
	if err := os.MkdirAll(outputDir, os.ModePerm); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// 4. Prepare the paths for the output files.
	baseName := filepath.Base(inputFile)
	extension := filepath.Ext(baseName)
	fileNameWithoutExt := baseName[:len(baseName)-len(extension)]

	// The manifest file (playlist) will have an .m3u8 extension.
	outputPlaylist := filepath.Join(outputDir, fileNameWithoutExt+".m3u8")
	// Define a pattern for the video segment filenames.
	// %03d will create numbered files like segment_000.ts, segment_001.ts, etc.
	segmentPattern := filepath.Join(outputDir, fileNameWithoutExt+"_segment_%03d.ts")

	fmt.Printf("\nStarting video segmentation for: %s\n", inputFile)
	fmt.Printf(" > Target segment duration: %d seconds\n", segmentTime)
	fmt.Printf(" > Output directory: %s\n\n", outputDir)

	// 5. Construct and execute the FFmpeg command.
	// This command tells FFmpeg to create an HLS playlist.
	// -c:a copy -c:v copy: Copies the audio and video streams without re-encoding, which is very fast.
	// -hls_time [seconds]: Sets the segment duration.
	// -hls_list_size 0: Keeps all segments in the playlist (for video-on-demand).
	// -hls_segment_filename [pattern]: Tells FFmpeg how to name the segment files.
	cmd := exec.Command("ffmpeg",
		"-i", inputFile,
		"-c:a", "copy",
		"-c:v", "copy",
		"-hls_time", strconv.Itoa(segmentTime),
		"-hls_list_size", "0",
		"-hls_segment_filename", segmentPattern,
		outputPlaylist,
	)

	// To see the progress from FFmpeg in our terminal, we'll pipe its output.
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command.
	err := cmd.Run()
	if err != nil {
		log.Fatalf("FFmpeg command failed: %v", err)
	}

	fmt.Printf("\n✓ Video segmentation completed successfully!\n")
	fmt.Printf("Manifest file: %s\n", outputPlaylist)
}
