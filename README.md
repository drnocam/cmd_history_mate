# Cmd History Mate

> A powerful Terminal User Interface (TUI) for managing, organizing, and executing shell commands efficiently.

![Main Interface Placeholder](./screenshots/main_view.png)
*Replace the above image with a screenshot of the main interface.*

## 📖 Overview

**Cmd History Mate** is a developer tool designed to streamline your command-line workflow. It allows you to browse your file system, manage a library of useful commands, and execute them directly within a unified interface. Built with Go and the modern Charm ecosystem, it offers a robust and aesthetically pleasing experience.

## ✨ Features

- **📂 File System Navigation**: Browse your project directories with an intuitive file tree.
- **⚡ Command Management**: Create, edit, and organize your frequently used commands.
- **🚀 Interactive Execution**: Run commands directly from the TUI and view output in a dedicated pane.
- **💾 Persistent Storage**: Your commands and history are safely stored locally using SQLite.
- **🎨 Modern TUI**: A beautiful, responsive terminal interface powered by Bubble Tea and Lipgloss.
- **📁 Directory Picker**: Press **Ctrl+T** during command editing to browse and insert file/directory paths.
- **🔍 Smart Search**: Search mode doesn't interfere with keyboard shortcuts (a/e/s/q).
- **📦 100+ Linux Commands**: Pre-loaded seed data with common Linux commands and descriptions.
- **🔄 Database Reset**: Use `--reset` flag to clear and reseed the database.

## 🛠️ Tech Stack

- **Language**: [Go](https://go.dev/)
- **TUI Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Styling**: [Lipgloss](https://github.com/charmbracelet/lipgloss)
- **Components**: [Bubbles](https://github.com/charmbracelet/bubbles)
- **Database**: [SQLite](https://sqlite.org/) (via [modernc.org/sqlite](https://gitlab.com/cznic/sqlite))

## 🏗️ Project Skeleton

The project follows a Clean Architecture structure to ensure separation of concerns and maintainability.

```mermaid
graph TD
    User[User] -->|Interacts| UI["UI Layer (Bubble Tea)"]
    UI -->|Triggers Actions| UseCase[UseCase Layer]
    UseCase -->|Reads/Writes| Repo[Repository Layer]
    Repo -->|Queries| DB[("SQLite Database")]
    UI -->|Executes Commands| Shell[System Shell]
    Shell -->|Returns Output| UI
```

### Directory Structure

- **`cmd/`**: Contains the main application entry point (`main.go`).
- **`internal/`**: Private application code.
    - **`domain/`**: Defines core business entities (Command, Category, Tag, etc.).
    - **`repository/`**: Implements data access logic (SQLite operations).
    - **`usecase/`**: Contains business logic and application services.
    - **`ui/`**: Implements the Terminal User Interface using Bubble Tea models and components.

## 🚀 Getting Started

### Prerequisites

- Go 1.21 or higher
- A terminal emulator with TrueColor support

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/drnocam/cmd-history-mate.git
   cd cmd-history-mate
   ```

2. Build the project:
   ```bash
   go build -o cmd-history-mate cmd/main.go
   ```

3. Run the application:
   ```bash
   ./cmd-history-mate
   ```

4. Reset database and reload seed data:
   ```bash
   ./cmd-history-mate --reset
   ```

## 🎮 Usage

The interface is divided into three main panes: **File Tree** (Left), **Command List** (Top Right), and **Output** (Bottom Right).

### Key Bindings

| Key | Action |
| :--- | :--- |
| **Tab** | Switch focus between panes |
| **q** / **Ctrl+c** | Quit application |
| **?** | Toggle Help overlay |

#### File Tree Pane
- **Up / Down**: Navigate files
- **Enter**: Enter directory
- **i**: Toggle path info
- **p**: Toggle bookmark

#### Command List Pane
- **Up / Down**: Select command
- **Enter**: Execute selected command
- **a**: Add new command
- **e**: Edit selected command
- **s**: Save last executed command
- **/**: Search commands (shortcuts disabled during search)

#### Output Pane
- **Up / Down**: Scroll output

#### Directory Picker (Ctrl+T in Execute Dialog)
- **h / Left**: Go to parent directory
- **l / Right / Enter**: Enter directory or select file
- **j / k**: Navigate up/down
- **Tab**: Select current path
- **Esc**: Cancel

## 📸 Screenshots

### Command Execution
![Execution Placeholder](./screenshots/execution.png) 

### Form Input
![Form Placeholder](./screenshots/form.png) 

### Execute Result
![Form Placeholder](./screenshots/result.png) 

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

[MIT License](LICENSE)
