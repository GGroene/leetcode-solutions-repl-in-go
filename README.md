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

To start up the interface, execute the following command:
```
go run fun.go
```
This will enter you into the REPL and show you a prompt in the form of `(_)>`.
Note that you can also build a binary using `go build fun.go` and run the executable that is produced.

### Utility commands

To exit out of the interface and back into your shell, type `exit`, `q`, or `qq`. The inclusion of `qq` will be made clear shortly.
Of course, the system's termination command will also do the job (`Ctrl+C` on linux).

To print out a list of the available problems (which have been implemented thus far), type `help`, `h` or `?`.
This list will provide the number of the problem, alongside its title as given by the leetcode website.

### Testing a problem

If you decide to test a problem, type out its problem number (as given by the help function or the website) and hit return.

Below a whitespace will be given the expected input format (where `(white)` indicates a whitespace), and what the output will represent.
The prompt will now change from `(_)>` to displaying the problem number instead. For example, if 22 has been selected, `(22)>` will now show.

If the provided problem number is not an integer, a syntax error will be thrown, but nothing else will happen. If it is an integer but not in the list of available (possibly in progress) solutions, this will also be disclosed.

To exit back out to the problem selection interface (`(_)>`), type `exit` or `q`.
This is were the command `qq` differs: this command drops you back into your shell instantly.
