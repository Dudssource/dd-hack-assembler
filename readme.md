# HACK Assembler (Golang)

Simple (zero dependency) implementation of an Assembler for the HACK Machine language, as part of the course [Nand to Tetris](https://www.nand2tetris.org/), written in Golang.

![hack-specification](./docs/hack-machine-language.png)

## How to use

The `hackasm/testdata` folder includes a few examples of valid HACK Assembly files.

In order to run the assembler, the following is required:

* Golang >= v1.25.0

Example:

```shell
go run main.go -s hackasm/testdata/Add.asm -o Add.hack -x
```

Usage:

```plaintext
Usage of hackasm:
  -o string
        HACK assembler output file
  -s string
        HACK assembler source file
  -x    Debug translation
```

## Screenshot

![hackasm-example](./docs/hackasm-example.png)

## Copyright

The HACK Machine Language and it's specification, are part of the course Nand to Tetris ([https://www.nand2tetris.org/](https://www.nand2tetris.org/)) - copyright Noam Nisan and Shimon Schocken