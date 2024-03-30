#include <iostream>
#include "logger.hpp"
#include <string>
#include <array>
#include <memory>
#include <stdio.h>
#include <stdexcept>
#include <fstream>
#ifdef _WIN32
#include <windows.h>
#include <tchar.h>
#include <pdh.h>
#include <pdhmsg.h>
#else
#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <unistd.h>
#include <cairo.h>
#endif

class SystemCalls
{
public:
#ifdef _WIN32
    std::string getCurrentSong() const
    {

        HWND hwnd = FindWindowA("SpotifyMainWindow", NULL);
        if (hwnd == NULL)
        {
            // Log::message("Spotify is not running.");
            return "";
        }

        char title[256];
        GetWindowTextA(hwnd, title, sizeof(title));

        std::string song = title;
        if (song == "Spotify")
        {
            // Log::message("No song is currently playing.");
            return "";
        }

        return song;
    }

    void autoClicker(int x, int y, int clicks) const
    {
        for (int i = 0; i < clicks; i++)
        {
            SetCursorPos(x, y);
            mouse_event(MOUSEEVENTF_LEFTDOWN, x, y, 0, 0);
            mouse_event(MOUSEEVENTF_LEFTUP, x, y, 0, 0);
            Sleep(100);
        }
    }

    void moveMouse(int x, int y) const
    {
        SetCursorPos(x, y);
    }

    int getBatteryLevel() const
    {
        SYSTEM_POWER_STATUS status;
        if (GetSystemPowerStatus(&status))
        {
            return static_cast<int>(status.BatteryLifePercent);
        }
        else
        {
            return -1;
        }
    }

    int getCpuUsage() const
    {
        PDH_HQUERY cpuQuery;
        PDH_HCOUNTER cpuTotal;
        PDH_FMT_COUNTERVALUE counterVal;

        PdhOpenQuery(NULL, 0, &cpuQuery);
        PdhAddCounterW(cpuQuery, L"\\Processor(_Total)\\% Processor Time", 0, &cpuTotal);
        PdhCollectQueryData(cpuQuery);

        Sleep(1000);

        PdhCollectQueryData(cpuQuery);
        PdhGetFormattedCounterValue(cpuTotal, PDH_FMT_DOUBLE, NULL, &counterVal);

        PdhCloseQuery(cpuQuery);

        return static_cast<int>(counterVal.doubleValue);
    }

    int getRamUsage() const
    {
        MEMORYSTATUSEX statex;
        statex.dwLength = sizeof(statex);
        GlobalMemoryStatusEx(&statex);

        DWORDLONG totalPhysMem = statex.ullTotalPhys;
        DWORDLONG physMemUsed = totalPhysMem - statex.ullAvailPhys;

        return static_cast<int>((physMemUsed * 100) / totalPhysMem);
    }

    bool createImg(std::string path, std::string text, int width = 1600, int height = 900) const
    {
        // Create a memory DC compatible with the screen
        HDC hdc = CreateCompatibleDC(NULL);
        if (hdc == NULL)
        {
            return false;
        }

        // Create a bitmap compatible with the DC
        HBITMAP hbitmap = CreateCompatibleBitmap(hdc, width, height);
        if (hbitmap == NULL)
        {
            DeleteDC(hdc);
            return false;
        }

        // Select the bitmap object into the specified device context
        HBITMAP hOldBitmap = (HBITMAP)SelectObject(hdc, hbitmap);
        if (hOldBitmap == NULL)
        {
            DeleteObject(hbitmap);
            DeleteDC(hdc);
            return false;
        }

        // Draw on the bitmap
        RECT rect = {0, 0, width, height};
        HBRUSH brush = CreateSolidBrush(RGB(0, 0, 0));
        FillRect(hdc, &rect, brush);

        SetTextColor(hdc, RGB(255, 255, 255));
        SetBkColor(hdc, RGB(0, 0, 0));
        LPCWSTR wideText = std::wstring(text.begin(), text.end()).c_str();
        TextOutW(hdc, 10, 10, wideText, text.size());
    
        // Save the bitmap to a file
        BITMAPFILEHEADER fileheader;
        BITMAPINFOHEADER infoheader;

        fileheader.bfType = 0x4D42; // BM
        fileheader.bfSize = sizeof(fileheader) + sizeof(infoheader) + width * height * 4;
        fileheader.bfOffBits = sizeof(fileheader) + sizeof(infoheader);

        infoheader.biSize = sizeof(infoheader);
        infoheader.biWidth = width;
        infoheader.biHeight = height;
        infoheader.biPlanes = 1;
        infoheader.biBitCount = 32; // four 8-bit components
        infoheader.biCompression = BI_RGB;
        infoheader.biSizeImage = width * height * 4;

        std::ofstream file(path, std::ios::binary);
        file.write((char *)&fileheader, sizeof(fileheader));
        file.write((char *)&infoheader, sizeof(infoheader));
        file.write((char *)hbitmap, width * height * 4);

        // Clean up
        SelectObject(hdc, hOldBitmap);
        DeleteObject(hbitmap);
        DeleteDC(hdc);

        return true;
    }
#else
    std::string getCurrentSong() const
    {
        return "Linux Simple Song";
    }

    void autoClicker(int x, int y, int clicks) const
    {
        Display *display = XOpenDisplay(NULL);

        if (display == NULL)
        {
            fprintf(stderr, "Error: Unable to open display\n");
            exit(EXIT_FAILURE);
        }

        Window root = DefaultRootWindow(display);

        for (int i = 0; i < clicks; i++)
        {
            XEvent event;
            memset(&event, 0x00, sizeof(event));

            event.type = ButtonPress;
            event.xbutton.button = 1;
            event.xbutton.same_screen = True;
            event.xbutton.x = x;
            event.xbutton.y = y;

            XQueryPointer(display, root, &event.xbutton.root, &event.xbutton.window, &event.xbutton.x_root, &event.xbutton.y_root, &event.xbutton.x, &event.xbutton.y, &event.xbutton.state);

            event.xbutton.subwindow = event.xbutton.window;

            while (event.xbutton.subwindow)
            {
                event.xbutton.window = event.xbutton.subwindow;
                XQueryPointer(display, event.xbutton.window, &event.xbutton.root, &event.xbutton.subwindow, &event.xbutton.x_root, &event.xbutton.y_root, &event.xbutton.x, &event.xbutton.y, &event.xbutton.state);
            }

            if (XSendEvent(display, PointerWindow, True, 0xfff, &event) == 0)
                fprintf(stderr, "Error\n");

            XFlush(display);

            usleep(100000);

            event.type = ButtonRelease;
            event.xbutton.state = 0x100;

            if (XSendEvent(display, PointerWindow, True, 0xfff, &event) == 0)
                fprintf(stderr, "Error\n");

            XFlush(display);

            usleep(100000);
        }
    }

    int getBatteryLevel() const
    {
        // call this command line command to get the battery level
        // first we need to identify the directory is BAT0 or BAT1
        std::string command = "ls /sys/class/power_supply/";
        std::string result = exec(command.c_str());
        std::string batteryDirectory = "";

        if (result.find("BAT0") != std::string::npos)
        {
            batteryDirectory = "BAT0";
        }
        else if (result.find("BAT1") != std::string::npos)
        {
            batteryDirectory = "BAT1";
        }
        else
        {
            return 0;
        }

        // now we can get the battery level
        command = "cat /sys/class/power_supply/" + batteryDirectory + "/capacity";
        result = exec(command.c_str());
        return std::stoi(result);
    }

    int getCpuUsage() const
    {
        std::string line;
        std::ifstream statStream("/proc/stat");
        getline(statStream, line);
        size_t previdle, prevtotal, idle, total;
        sscanf(line.c_str(), "cpu  %*d %*d %*d %lu %*d %*d %*d %*d %*d", &previdle); // Correct this line

        usleep(100000);

        statStream.seekg(0);
        getline(statStream, line);
        sscanf(line.c_str(), "cpu  %*d %*d %*d %lu %*d %*d %*d %*d %*d", &idle); // Correct this line

        return static_cast<int>(100 * ((total - prevtotal) - (idle - previdle)) / (total - prevtotal));
    }

    int getRamUsage() const
    {
        std::string line;
        std::ifstream meminfoStream("/proc/meminfo");
        getline(meminfoStream, line);
        int totalMem;
        sscanf(line.c_str(), "MemTotal:        %d kB", &totalMem);

        getline(meminfoStream, line);
        int freeMem;
        sscanf(line.c_str(), "MemFree:         %d kB", &freeMem);

        return static_cast<int>(100 * (totalMem - freeMem) / totalMem);
    }

    bool createImg(const char *path, const char *text, int width = 1600, int height = 900)
    {
        cairo_surface_t *surface = cairo_image_surface_create(CAIRO_FORMAT_ARGB32, width, height);
        cairo_t *cr = cairo_create(surface);

        // Fill the image with black
        cairo_set_source_rgb(cr, 0, 0, 0);
        cairo_paint(cr);

        // Set the font and size
        cairo_select_font_face(cr, "Arial", CAIRO_FONT_SLANT_NORMAL, CAIRO_FONT_WEIGHT_NORMAL);
        cairo_set_font_size(cr, 13);

        // Set the color to white
        cairo_set_source_rgb(cr, 1, 1, 1);

        // Draw the text
        cairo_move_to(cr, 10, 10);
        cairo_show_text(cr, text);

        // Write the image to a file
        cairo_surface_write_to_png(surface, path);

        // Clean up
        cairo_destroy(cr);
        cairo_surface_destroy(surface);

        return true;
    }

private:
    std::string exec(const char *cmd) const
    {
        std::array<char, 128> buffer;
        std::string result;
        std::unique_ptr<FILE, decltype(&pclose)> pipe(popen(cmd, "r"), pclose);
        if (!pipe)
        {
            throw std::runtime_error("popen() failed!");
        }
        while (fgets(buffer.data(), buffer.size(), pipe.get()) != nullptr)
        {
            result += buffer.data();
        }
        return result;
    }
#endif
};