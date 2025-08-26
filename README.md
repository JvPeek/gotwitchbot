# Twitch Chat Command Bot

This Go program anonymously reads Twitch chat for a specified user and triggers HTTP GET requests based on chat commands. It's designed for simple integrations, such as controlling local network devices or triggering webhooks.

## Features

*   **Anonymous Twitch Chat Reading:** Connects to Twitch IRC without requiring an OAuth token.
*   **Configurable Commands:** Define chat commands and their corresponding base URLs in a JSON configuration file.
*   **Dynamic URL Construction:** Appends chat message arguments directly to the configured base URL for flexible control.

## Setup

1.  **Configuration File (`config.json`):**
    Create a `config.json` file in the same directory as the `twitch_bot` executable with the following structure:

    ```json
    {
        "twitch_channel": "your_twitch_channel_name",
        "commands": {
            "!command1": "http://your.base.url/path?param=",
            "!command2": "http://another.base.url/action?id="
        }
    }
    ```
    *   `twitch_channel`: The Twitch channel you want to monitor (e.g., "nerubicon").
    *   `commands`: A map where keys are the chat commands (e.g., `!red`, `!green`) and values are the base URLs. The program will append any text following the command in the chat message to this base URL.

    **Example `config.json`:**
    ```json
    {
        "twitch_channel": "nerubicon",
        "commands": {
            "!red": "http://192.168.125.153/win&PL=",
            "!green": "http://192.168.125.153/win&PL="
        }
    }
    ```

## Building the Program

Make sure you have Go installed (version 1.16 or higher recommended).

1.  **Initialize Go Module:**
    ```bash
    go mod init chrisbot
    ```
2.  **Clean up Dependencies:**
    ```bash
    go mod tidy
    ```
3.  **Build the Executable:**
    ```bash
    go build -o twitch_bot
    ```
    This will create an executable named `twitch_bot` in your current directory.

## Running the Program

Navigate to the directory where you built the `twitch_bot` executable and run:

```bash
./twitch_bot
```

The bot will connect to Twitch and start listening for commands in the specified channel.

## Usage

Once the bot is running, users in the monitored Twitch channel can type commands.

**Example:**

If your `config.json` has:
`"!red": "http://192.168.125.153/win&PL="`

And a user types in Twitch chat:
`!red 13`

The bot will make an HTTP GET request to:
`http://192.168.125.153/win&PL=13`

Any text after the command will be appended to the base URL.
