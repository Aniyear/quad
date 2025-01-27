# Drawing CLI Application


## Features

- Choose from five different frame styles: A, B, C, D, and E.
- Input frame dimensions (width and height) interactively.
- Validates user input to ensure proper frame selection and dimensions.

## File Structure

- `bonys.go`: Handles user input and validation.
- `quad.go`: Contains functions for drawing frames based on user input.

## How to Run

### Prerequisites

- Go installed on your system.

### Steps

1. Clone this repository:
    ```bash
    git clone <https://01.tomorrow-school.ai/git/abaiboss/Quad01.git>
    cd <repository-folder>
    ```

2. Run the program:
    ```bash
    go run .
    ```

## Usage

When the program starts, it will prompt you to choose a frame type:
Enter a valid option (A, B, C, D, or E). If an invalid option is entered, you will be asked to try again.
After selecting a frame type, you will be prompted to enter the frame dimensions:


## Code Structure

### `main.go`

Contains the main function that orchestrates the program:
- Calls functions from `bonys.go` to handle user input.
- Calls frame-drawing functions from `quad.go` based on user input.

### `bonys.go`

Provides the following functions:
- `GetFrameType(scanner *bufio.Scanner) string`: Prompts the user to select a frame type and validates input.
- `GetDimensions(scanner *bufio.Scanner) (int, int)`: Prompts the user to enter dimensions and validates input.

### `quad.go`

Contains functions for drawing frames:
- `QuadA`, `QuadB`, `QuadC`, `QuadD`, `QuadE`: Define specific frame styles.
- `QuadMain`: General function to draw frames based on input dimensions and symbols.

## Contributing

Feel free to submit issues or pull requests if you have suggestions for improving this project.

## License

This project in Tomorrow_school.ai - 01.edu

## Acknowledgments

Written in Go, inspired by Aniyar Baibossyn(abaiboss)
Aishabibi Mustafayeva(amustafa)
Rassul Aitkali(raaitkali)





