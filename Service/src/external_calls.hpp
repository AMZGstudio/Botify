#include <iostream>
#include "logger.hpp"
#include <windows.h>
#include <string>
#include <stdio.h>
#include <tchar.h>

class ExternalCalls {
public:
    virtual std::string getCurrentSong() const = 0; // Pure virtual function
};

class WindowsCalls : public ExternalCalls {
public:
    std::string getCurrentSong() const override {
        // Windows-specific implementation here
        Log::message("Windows-specific implementation here");

        HWND hwnd = FindWindowA("SpotifyMainWindow", NULL);
        if (hwnd == NULL) {
            Log::message("Spotify is not running.");
            return "";
        }

        char title[256];
        GetWindowTextA(hwnd, title, sizeof(title));

        std::string song = title;
        if (song == "Spotify") {
            Log::message("No song is currently playing.");
            return "";
        }

        return song;
    }
};

class LinuxCalls : public ExternalCalls {
public:
    std::string getCurrentSong() const override {
        // Linux Simple-specific implementation here
        Log::message("Linux Simple-specific implementation here");
        return "Linux Simple Song";
    }
};

class LinuxTerminalCalls : public ExternalCalls {
public:
    std::string getCurrentSong() const override {
        // Linux Terminal-specific implementation here
        Log::message("Linux Terminal-specific implementation here");
        return "Linux Terminal Song";
    }
};