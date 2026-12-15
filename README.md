# leetcode solutions + REPL in go



## What is leetcode

Leetcode is a website containing algorithm programming challenges, ranging from simple problems to very complex.

Every challenge has a number assigned to it, and a title. The problems consist of a set of requirements to be implemented in a single function which can be tested against a host of test cases (often including extreme edge cases).

When submitting your solution, the test cases are checked, as well as the time and memory requirements of the algorithm (based on big _O_).

## What is this project

I have made this project in order to test solutions to leetcode problems in an interactive way using a REPL-style interface.
I have written the project in go, since it is a language I am already somewhat familiar with and enjoy using.

## How to use the interface

### Running the program

To start up the interface, executing the following command from the user shell:
```
go run main.go
```
will enter the user into a REPL-style of command line interface, and initially show the problem selection interface prompt `(_)>`.
Note that the user can also build a binary using `go build main.go` and run the executable that is produced.

### Utility commands

To exit out of this interface and back into the user shell, the user can use the commands `exit`, `q`, and `qq`. The inclusion of the specific command `qq` will be made clear later on.
Of course, the system's termination command will also do the job (`Ctrl+C` on linux).

A list of the available problems (which have been implemented thus far) can be printed using the commands `help`, `h` or `?` when in the problem selection interface prompt `(_)>`.
This list will provide the number of the problem, alongside its title as given by the leetcode website.

### Testing a problem

If the user has chosen a problem (from the available problem set) to test, they can do so by typing out the problem number (as given by the help function or the leetcode website) when in the problem selection prompt `(_)>` and hit return.

Below a whitespace will be given the expected input format (where `(white)` indicates a whitespace), and what the output will represent.
The prompt will now change from `(_)>` to displaying the problem number instead. For example, if 22 has been selected, `(22)>` will now show.

If the provided problem number is not an integer, a syntax error will be shown to the user. If the input is integer but not in the list of available (possibly unfinished) solutions, this will also be disclosed to the user. In both of these cases, the user will fall back to the problem selection interface `(_)>`.

To exit back out to the problem selection interface `(_)>` when in a specific problem testing interface (such as `(22)>` of the earlier example), this can be done by typing either `exit` or `q` and pressing return.
This is were the command `qq` differs from before: this command terminates the entire program and will drop the user back into their shell instantly.

## Running the tests

Every solution has its own test file in `src`, and the interface itself is tested in `main_test.go`. The user can run all of them with:
```
go test ./src/... && go test main.go main_test.go
```
