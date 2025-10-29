package main

import (
	"fmt"
	"log"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/atotto/clipboard"
	regen "github.com/zach-klippenstein/goregen"
)

func main() {

	type CharsConfig struct {
		Length int
		Lower  bool
		Upper  bool
		Number bool
		Symbol bool
	}
	type Config struct {
		Logging          bool
		Use_Os_Clipboard bool
		Stdout           bool
		Chars            CharsConfig `toml:"chars"`
	}

	conf := Config{
		Logging:          true,
		Use_Os_Clipboard: true,
		Stdout:           true,
		Chars: CharsConfig{
			Length: 14,
			Lower:  true,
			Upper:  true,
			Number: true,
			Symbol: true,
		},
	}
	// ignore toml reading error
	toml.DecodeFile("rr.toml", &conf)

	var regex_heading string
	var regex string
	var chars_qty int
	if conf.Chars.Lower {
		regex_heading = "[:lower:]{1}"
		regex += "[:lower:]"
		chars_qty++
	}
	if conf.Chars.Upper {
		regex_heading += "[:upper:]{1}"
		regex += "[:upper:]"
		chars_qty++
	}
	if conf.Chars.Number {
		regex_heading += "[:digit:]{1}"
		regex += "[:digit:]"
		chars_qty++
	}
	if conf.Chars.Symbol {
		regex_heading += "[:punct:]{1}"
		regex += "[:punct:]"
		chars_qty++
	}
	length := conf.Chars.Length
	if length < chars_qty {
		fmt.Println("Error length is too short.")
		return
	}
	pattern := fmt.Sprintf("%s[%s]{%d}", regex_heading, regex, length-chars_qty)

	phrase, err := regen.Generate(pattern)
	if err != nil {
		fmt.Println("Error generating phrase:", err)
		return
	}

	if conf.Use_Os_Clipboard {
		clipboard.WriteAll(phrase)
		fmt.Printf("rr: done -> %s", phrase)
	}

	if conf.Logging {
		logFilePath := "rr.log"
		file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			fmt.Println("Error writing log file:", err)
			return
		}
		defer file.Close()
		log.SetOutput(file)
		log.SetFlags(log.Ldate | log.Ltime)
		log.Println(phrase)
	}
}
