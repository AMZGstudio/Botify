#include <iostream>
#include "../../src/logger.hpp"
#include "../../src/system_calls.hpp"

#include <string>
#include <array>
#include <memory>
#include <stdio.h>
#include <stdexcept>
#include <fstream>
#include <cstdlib>

#ifdef _WIN32
#include <windows.h>
#include <tchar.h>
#include <pdh.h>
#include <pdhmsg.h>
#include <shellapi.h>
#include <vector>
#include <shlobj.h>
#include <comdef.h>
#else
#include <X11/Xlib.h>
#include <X11/keysym.h>
#include <X11/Xutil.h>
#include <unistd.h>
#include <cairo.h>
#include <cstring>
#endif
#include <experimental/filesystem>
#include <filesystem>
#include <objbase.h>

#ifdef _WIN32
std::string SystemCalls::getCurrentSong() const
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

void SystemCalls::autoClicker(int x, int y, int clicks) const
{
    for (int i = 0; i < clicks; i++)
    {
        SetCursorPos(x, y);
        mouse_event(MOUSEEVENTF_LEFTDOWN, x, y, 0, 0);
        mouse_event(MOUSEEVENTF_LEFTUP, x, y, 0, 0);
        Sleep(100);
    }
}

void SystemCalls::moveMouse(int x, int y) const
{
    SetCursorPos(x, y);
}

int SystemCalls::getBatteryLevel() const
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

int SystemCalls::getCpuUsage() const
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

int SystemCalls::getRamUsage() const
{
    MEMORYSTATUSEX statex;
    statex.dwLength = sizeof(statex);
    GlobalMemoryStatusEx(&statex);

    DWORDLONG totalPhysMem = statex.ullTotalPhys;
    DWORDLONG physMemUsed = totalPhysMem - statex.ullAvailPhys;

    return static_cast<int>((physMemUsed * 100) / totalPhysMem);
}

bool SystemCalls::createImg(std::string path, std::string text, int width = 1600, int height = 900) const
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

    // Create a larger font
    HFONT hFont = CreateFont(48, 0, 0, 0, FW_DONTCARE, FALSE, FALSE, FALSE, ANSI_CHARSET, OUT_TT_PRECIS, CLIP_DEFAULT_PRECIS, DEFAULT_QUALITY, DEFAULT_PITCH | FF_DONTCARE, TEXT("Arial"));

    // Select the font into the device context
    HFONT hOldFont = (HFONT)SelectObject(hdc, hFont);

    // Calculate the size of the text
    SIZE textSize;
    GetTextExtentPoint32W(hdc, wideText, text.size(), &textSize);

    // Calculate the starting point to draw the text
    int textStartX = (width - textSize.cx) / 2;
    int textStartY = (height - textSize.cy) / 2;

    // Draw the text
    TextOutW(hdc, textStartX, textStartY, wideText, text.size());

    // Clean up: select the old font back into the device context and delete the larger font
    SelectObject(hdc, hOldFont);
    DeleteObject(hFont);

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

    std::vector<BYTE> bitmapData(infoheader.biSizeImage);
    GetDIBits(hdc, hbitmap, 0, height, bitmapData.data(), (BITMAPINFO *)&infoheader, DIB_RGB_COLORS);

    std::ofstream file(path, std::ios::binary);
    file.write((char *)&fileheader, sizeof(fileheader));
    file.write((char *)&infoheader, sizeof(infoheader));
    file.write((char *)bitmapData.data(), bitmapData.size());

    // Clean up
    SelectObject(hdc, hOldBitmap);
    DeleteObject(hbitmap);
    DeleteDC(hdc);

    return true;
}

void SystemCalls::openUrlInBrowser(const std::string &url) const
{
    std::wstring wideUrl(url.begin(), url.end());
    ShellExecuteW(NULL, L"open", wideUrl.c_str(), NULL, NULL, SW_SHOWNORMAL);
}

void SystemCalls::minimizeAllWindows()
{
    keybd_event(VK_LWIN, 0, 0, 0);               // Press the left Win key
    keybd_event('D', 0, 0, 0);                   // Press the 'D' key
    keybd_event('D', 0, KEYEVENTF_KEYUP, 0);     // Release the 'D' key
    keybd_event(VK_LWIN, 0, KEYEVENTF_KEYUP, 0); // Release the left Win key

    ShowWindow(FindWindow(NULL, NULL), SW_MINIMIZE);

    HWND hwndShellTray = FindWindow("Shell_TrayWnd", NULL);
    if (hwndShellTray)
    {
        SendMessage(hwndShellTray, WM_COMMAND, (WPARAM)419, 0);
    }

    std::cout << "Minimized all windows" << std::endl;
}

bool SystemCalls::listenForAltY()
{
    while (true)
    {
        if ((GetAsyncKeyState(VK_MENU) & 0x8000) && (GetAsyncKeyState('Y') & 0x8000))
        {
            std::cout << "User pressed Alt+Y" << std::endl;
            return true;
        }
    }
}

bool SystemCalls::isProgramRunning(const std::string &processName)
{
    HANDLE hSnapshot = CreateToolhelp32Snapshot(TH32CS_SNAPPROCESS, 0);
    if (hSnapshot == INVALID_HANDLE_VALUE)
    {
        std::cerr << "Failed to create snapshot of running processes. Error code: " << GetLastError() << std::endl;
        return false;
    }

    PROCESSENTRY32 processEntry;
    processEntry.dwSize = sizeof(PROCESSENTRY32);

    if (!Process32First(hSnapshot, &processEntry))
    {
        CloseHandle(hSnapshot);
        std::cerr << "Failed to retrieve information about the first process in the snapshot. Error code: " << GetLastError() << std::endl;
        return false;
    }

    bool processFound = false;

    do
    {
        std::string currentProcessName = processEntry.szExeFile;
        if (_stricmp(processName.c_str(), currentProcessName.c_str()) == 0)
        {
            processFound = true;
            break;
        }
    } while (Process32Next(hSnapshot, &processEntry));

    CloseHandle(hSnapshot);

    return processFound;
}

bool SystemCalls::changeBackground(std::string path)
{
    // add the full path if its a relative path
    if (path.find(":") == std::string::npos)
    {
        path = std::filesystem::current_path().string() + "\\" + path;
        Log::message("Full path: " + path);
    }
    std::wstring stemp = std::wstring(path.begin(), path.end());
    LPCWSTR wallpaperPath = stemp.c_str();

    if (SystemParametersInfoW(SPI_SETDESKWALLPAPER, 0, (PVOID)wallpaperPath, SPIF_UPDATEINIFILE))
    {
        return true;
    }
    else
    {
        DWORD error = GetLastError();
        std::cout << "Failed to set wallpaper. Error code: " << error << std::endl;
        return false;
    }
}

void SystemCalls::showMessage(const std::string& title, const std::string& message) const
{
    std::wstring wTitle = std::wstring(title.begin(), title.end());
    std::wstring wMessage = std::wstring(message.begin(), message.end());

    MessageBoxW(NULL, wMessage.c_str(), wTitle.c_str(), MB_OK);
    // make the message box appear on top of all windows
    SetWindowPos(NULL, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE | SWP_NOSIZE);
}

#else

bool SystemCalls::isProgramRunning(const std::string &programName)
{
    std::string search_item = programName;
    std::string search_string = "if pgrep -i \"" + search_item + "\" >/dev/null; then echo \"true\"; else echo \"false\"; fi";
    std::string value = execute_with_output(search_string.c_str());

    value.pop_back();
    return value;
}

std::string SystemCalls::getCurrentSong() const
{
    return "Linux Simple Song";
}

void SystemCalls::autoClicker(int x, int y, int clicks) const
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

int SystemCalls::getBatteryLevel() const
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

int SystemCalls::getCpuUsage() const
{
    std::string line;
    std::ifstream statStream("/proc/stat");
    getline(statStream, line);
    size_t previdle, prevtotal, idle, total;
    // initialize the variables
    previdle = prevtotal = idle = total = 0;
    sscanf(line.c_str(), "cpu  %*d %*d %*d %lu %*d %*d %*d %*d %*d", &previdle); // Correct this line

    usleep(100000);

    statStream.seekg(0);
    getline(statStream, line);
    sscanf(line.c_str(), "cpu  %*d %*d %*d %lu %*d %*d %*d %*d %*d", &idle); // Correct this line

    if (total == prevtotal)
    {
        return 0; // or some other appropriate value
    }

    return static_cast<int>(100 * ((total - prevtotal) - (idle - previdle)) / (total - prevtotal));
}

int SystemCalls::getRamUsage() const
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

bool SystemCalls::createImg(std::string path, std::string text, int width = 1600, int height = 900)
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

    // Calculate the text dimensions
    cairo_text_extents_t extents;
    cairo_text_extents(cr, text.c_str(), &extents);

    // Calculate the position to center the text
    double x = (width - extents.width) / 2 - extents.x_bearing;
    double y = (height - extents.height) / 2 - extents.y_bearing;

    // Draw the text
    cairo_move_to(cr, x, y);
    cairo_show_text(cr, text.c_str());

    // Write the image to a file
    cairo_surface_write_to_png(surface, path.c_str());

    // Clean up
    cairo_destroy(cr);
    cairo_surface_destroy(surface);

    return true;
}

void SystemCalls::openUrlInBrowser(const std::string &url) const
{
    std::string command = "xdg-open " + url;
    exec(command.c_str());
}

void SystemCalls::minimizeAllWindows()
{
    std::string command = "xdotool getactivewindow windowminimize";
    exec(command.c_str());
}

bool SystemCalls::listenForAltY()
{
    Display *display = XOpenDisplay(NULL);
    if (display == NULL)
    {
        return false;
    }

    Window root = DefaultRootWindow(display);
    XGrabKeyboard(display, root, True, GrabModeAsync, GrabModeAsync, CurrentTime);

    bool altPressed = false;
    bool yPressed = false;

    while (true)
    {
        XEvent ev;
        XNextEvent(display, &ev);

        if (ev.type == KeyPress)
        {
            KeySym key = XLookupKeysym(&ev.xkey, 0);
            if (key == XK_Alt_L || key == XK_Alt_R)
            {
                altPressed = true;
            }
            else if (key == XK_y)
            {
                yPressed = true;
            }
        }
        else if (ev.type == KeyRelease)
        {
            KeySym key = XLookupKeysym(&ev.xkey, 0);
            if (key == XK_Alt_L || key == XK_Alt_R)
            {
                altPressed = false;
            }
            else if (key == XK_y)
            {
                yPressed = false;
            }
        }

        if (altPressed && yPressed)
        {
            XUngrabKeyboard(display, CurrentTime);
            XCloseDisplay(display);
            return true;
        }
    }
}

bool SystemCalls::changeBackground(std::string path) {
    std::string command = "gsettings set org.gnome.desktop.background picture-uri file://" + path;
    std::string result = exec(command.c_str());
    return result.empty(); // If the command execution is successful, it should return an empty string
}

std::string SystemCalls::exec(const char *cmd) const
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
