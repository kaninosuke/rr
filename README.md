# rr - Random String Generator
![rr logo](logo_rr.png)
`rr` is a simple command-line tool written in Go to generate random strings. It's designed to be a quick and easy way to create passwords or any other random string you might need.

## Features

*   Generate random strings of a specified length.
*   Include or exclude lowercase letters, uppercase letters, numbers, and symbols.
*   Configuration via a simple `rr.toml` file.
*   Automatically copy the generated string to the clipboard.
*   Print the generated string to standard output.
*   Optionally log all generated strings to `rr.log`.

## Installation & Usage

1.  Ensure you have Go installed on your system.
2.  Clone the repository or download the source code.
3.  Build the executable:
    ```sh
    go build
    ```
4.  Run the tool:
    ```sh
    ./rr
    ```

The tool will generate a string based on the settings in `rr.toml` (or default values if the file doesn't exist).

## Configuration

You can configure `rr` by creating a `rr.toml` file in the same directory as the executable. If the file is not found, default settings will be used.

### Example `rr.toml`

```toml
# config
logging = true
use_os_clipboard = true
stdout = true

[chars]
length = 14
lower = true
upper = true
number = true
symbol = true
```

### Configuration Options

*   `logging` (boolean): If `true`, the generated string will be appended to `rr.log`.
*   `use_os_clipboard` (boolean): If `true`, the generated string will be copied to the system clipboard.
*   `stdout` (boolean): If `true`, the generated string will be printed to the console.

#### `[chars]` section

*   `length` (integer): The total length of the generated string.
*   `lower` (boolean): If `true`, include lowercase letters (`a-z`).
*   `upper` (boolean): If `true`, include uppercase letters (`A-Z`).
*   `number` (boolean): If `true`, include numbers (`0-9`).
*   `symbol` (boolean): If `true`, include symbols (e.g., `!@#$%^&*`).

## Dependencies

This project uses the following third-party Go modules:
*   `github.com/BurntSushi/toml` for parsing the configuration file.
*   `github.com/atotto/clipboard` for clipboard access.
*   `github.com/zach-klippenstein/goregen` for generating strings from regular expressions.
