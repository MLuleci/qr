package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	qr "example.com/qr/pkg"
)

var eccLevels = map[string]int{
	"L": qr.EclLow,
	"M": qr.EclMedium,
	"Q": qr.EclQuartile,
	"H": qr.EclHigh,
}

var rootCmd = &cobra.Command{
	Use: "qr",
	Short: "A simple QR code generator",
	Long: `A simple QR code generator that supports encoding numeric, alphanumeric, and binary data at various error correction levels.
Able to output QR codes in PNG format and display them in the terminal.`,
	Run: func(cmd *cobra.Command, args []string) {
		// output, _ := cmd.Flags().GetString("output")
		file, _ := cmd.Flags().GetString("file")
		data, _ := cmd.Flags().GetString("data")

		ecl, _ := cmd.Flags().GetString("ecl")
		mode, _ := cmd.Flags().GetString("mode")

		if !slices.Contains([]string{ "L", "M", "Q", "H" }, ecl) {
			cmd.PrintErrf("Invalid error correction level. Use one of: L, M, Q, H")
			return
		}

		if !slices.Contains([]string{ "auto", "numeric", "alphanumeric", "binary" }, mode) {
			cmd.PrintErrf("Invalid encoding mode. Use one of: auto, numeric, alphanumeric, binary")
			return
		}

		var reader io.Reader
		switch file {
			case "":
				// File not specified, must use data:
				reader = strings.NewReader(data)
			case "-":
				// Read from stdin:
				reader = cmd.InOrStdin()
			default:
				// Read from specified file:
				handle, err := os.Open(file)
				if err != nil {
					cmd.PrintErrf("Could not open source file '%s': %s", file, err)
					return
				}

				defer handle.Close()
				reader = handle
		}

		bytes, err := io.ReadAll(reader)
		if err != nil {
			cmd.PrintErrf("Could not read input: %s", err)
			return
		}

		var code qr.QRCode
		switch mode {
		case "auto":
			// Try each mode from least to most restrictive:
			code, err = qr.EncodeText(string(bytes), eccLevels[ecl])
			if err == nil {
				break
			}

			code, err = qr.EncodeNumbers(string(bytes), eccLevels[ecl])
			if err == nil {
				break
			}

			code, err = qr.EncodeBytes(bytes, eccLevels[ecl])
		case "numeric":
			code, err = qr.EncodeNumbers(string(bytes), eccLevels[ecl])
		case "alphanumeric":
			code, err = qr.EncodeText(string(bytes), eccLevels[ecl])
		case "binary":
			code, err = qr.EncodeBytes(bytes, eccLevels[ecl])
		default:
			panic("unexpected encoding mode")
		}

		if err != nil {
			cmd.PrintErrf("Failed to encode input: %s", err)
			return
		}

		fmt.Printf("%v\n", code)
	},
}

func init() {
	rootCmd.Flags().StringP("output", "o", "", "Output file name for the generated QR code (defaults to stdout if not specified)")
	
	rootCmd.Flags().StringP("file", "f", "", "Input file to encode in the QR code (or `-` for stdin)")
	rootCmd.Flags().StringP("data", "d", "", "Data to encode in the QR code (mutually exclusive with --file)")
	rootCmd.MarkFlagsMutuallyExclusive("file", "data")
	rootCmd.MarkFlagsOneRequired("file", "data")

	rootCmd.Flags().StringP("ecl", "e", "L", "Error correction level (L, M, Q, H)")
	rootCmd.Flags().StringP("mode", "m", "auto", "Encoding mode (auto, numeric, alphanumeric, binary)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}