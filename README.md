# Trash

**Trash** is a command-line utility for managing files and directories in the trash, compliant with the [XDg Trash specification 1.0](https://specifications.freedesktop.org/trash-spec/1.0/).

## Features

- **Trashing**: Moves files and directories to the trash.
- **Restoring**: Restores files and directories from the trash to their original location.
- **Listing**: Displays the files currently in the trash.
- **Purging**: Completely empties the trash.

## Requirements

- **Go**: Version 1.27.4 or higher.
- Unix/Linux-based operating system.

## Installation

1. Clone the repository:
   ```bash
   git clone https://forgejo.epag-home-internal.duckdns.org/epag/Trash-Cli.git
   cd Trash-Cli
   ```
2. Build the project:
    ```shell
    make build
    ```
3. Verify the build:
    ```shell
    ./trash --version
    ```
4. (Optional) Install the binary:
    ```shell
    sudo mv trash /usr/bin/
    ```

## Usage
Main Commands

- **Remove files or directories:**
    ```shell
    trash rm [file...]
    ```
    Aliases: `rm`, `delete`, `del`.

- **Restore a file:**
    ```shell
    trash restore [file]
    ```

- **List files in the trash:**
    ```shell
    trash list
    ```
    Option: `-l` o `--details` to show additional details.

- **Empty the trash:**
    ```shell
    trash purge
    ```

### Examples
- **Move a file to the trash:**
    ```shell
    trash rm example.txt
    ```
- **Restore a file from the trash:**
    ```shell
    trash restore example.txt
    ```
- **List files in the trash with details:**
    ```shell
    trash list --details
    ```
- **Empty the trash:**
    ```shell
    trash purge
    ```

## Versioning
The git tag is the single source of truth for the version:

- `internal/version/version.go` only contains the `dev` fallback.
- `make build` and `make release` inject the real version with `-ldflags`.
- `make version` prints the version that will be injected.
- `trash --version` prints the version of the running binary.

## CI and Releases
The workflow in `.forgejo/workflows/ci.yml` runs on pushes, pull requests and manually. On `v*` tags it also publishes a release. It executes, in order:

1. Lint: `make lint`
2. Tests: `make test`
3. Build: `make build`
4. On tags only: `make release` and publication of the artifacts in Forgejo Releases.

To publish a new release, push a version tag:

```shell
git tag v0.1.0
git push origin v0.1.0
```

`make release` creates Linux `amd64`/`arm64` tarballs plus `SHA256SUMS` in `dist/`. The workflow expects a Forgejo runner with the `docker` label.

## Project Structure
- `main.go`: Main entry point of the application.
- `cmd`: Contains the main commands (`remove`, `restore`, `list`, `purge`).
- `internal`: Contains the internal logic for managing the trash.
- `directive.rst`: XDG Trash specification for reference.

## Compliance with the XDG Trash Specification
This project implements the XDG Trash specification v1.0. For more details, see the [XDg Trash specification 1.0](https://specifications.freedesktop.org/trash-spec/1.0/).

## Contributing
1. Fork the repository.
2. Create a branch for your feature or fix:
3. Commit your changes:
4. Push the branch:
5. Open a pull request.

## License
See the `LICENSE` file for licensing details.

## Authors
- **Mikhail Ramendik**, **David Faure**, **Alexander Larsson**, **Ryan Lortie** - XDG Trash Specification.
- **The-EpaG** - CLI Implementation.

## Contact
- For questions or bug reports, open an issue on [Forgejo](https://forgejo.epag-home-internal.duckdns.org/epag/Trash-Cli/issues).
