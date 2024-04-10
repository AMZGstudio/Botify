#include <iostream>
#include "logger.hpp"
#include <string>
#include <array>
#include <memory>
#include <stdio.h>
#include <stdexcept>
#include <fstream>
#include <cstdlib>

#ifdef _WIN32
#include <windows.h>
#include <tlhelp32.h> // Include for CreateToolhelp32Snapshot and related structures
#include <tchar.h>
#include <pdh.h>
#include <pdhmsg.h>
#include <shellapi.h>
#include <vector>
#else
#include <X11/Xlib.h>
#include <X11/keysym.h>
#include <X11/Xutil.h>
#include <unistd.h>
#include <cairo.h>
#include <cstring>
#endif

class SystemCalls
{
public:
    std::string getCurrentSong() const;

    void autoClicker(int x, int y, int clicks) const;

    void moveMouse(int x, int y) const;

    int getBatteryLevel() const;

    int getCpuUsage() const;

    int getRamUsage() const;

    bool createImg(std::string path, std::string text, int width, int height) const;

    void openUrlInBrowser(const std::string& url) const;

    void minimizeAllWindows();

    bool listenForAltY();

    bool isProgramRunning(const std::string& processName);

    bool changeBackground(std::string path);

    void showMessage(const std::string& title, const std::string& message) const;

private:
    std::string exec(const char* cmd) const;

};