#include "start_service.hpp"
#include <thread>

#ifdef _WIN32
#include <windows.h>
#include <shellapi.h>
#include <tchar.h>
#else
#include <unistd.h>
#endif

// Function declarations
#ifdef _WIN32
LRESULT CALLBACK WindowProc(HWND hwnd, UINT uMsg, WPARAM wParam, LPARAM lParam);
void ShowContextMenu(HWND hwnd, POINT pt);
void ToggleConsoleVisibility();

// Tray icon data
NOTIFYICONDATA nidApp;

// Global variable to track console visibility
bool isConsoleVisible = false;
#endif

int main()
{
#ifdef _WIN32
    std::thread main_logic(start_service);
    main_logic.detach();

    // Windows specific code
    // Set up the window class
    WNDCLASS wc = {};
    wc.lpfnWndProc = WindowProc;
    wc.hInstance = GetModuleHandle(NULL);
    wc.lpszClassName = _T("ConsoleToggle");

    // Register the window class
    RegisterClass(&wc);

    // Create the window
    HWND hwnd = CreateWindowEx(0, _T("ConsoleToggle"), _T(""), 0, 0, 0, 0, 0, HWND_MESSAGE, NULL, NULL, NULL);

    // Set up the system tray icon
    nidApp.cbSize = sizeof(NOTIFYICONDATA);
    nidApp.hWnd = hwnd;
    nidApp.uID = 1; // Unique ID for the tray icon
    nidApp.uFlags = NIF_ICON | NIF_TIP | NIF_MESSAGE;
    nidApp.uCallbackMessage = WM_USER + 1;
    nidApp.hIcon = LoadIcon(NULL, IDI_APPLICATION);
    _tcscpy_s(nidApp.szTip, _T("ConsoleToggle"));

    Shell_NotifyIcon(NIM_ADD, &nidApp);

    // Hide the console window on startup
    HWND consoleWindow = GetConsoleWindow();
    if (consoleWindow != NULL)
    {
        ShowWindow(consoleWindow, SW_HIDE);
    }

    // Enter the message loop
    MSG msg = {};
    while (GetMessage(&msg, NULL, 0, 0))
    {
        TranslateMessage(&msg);
        DispatchMessage(&msg);
    }

    // Clean up the tray icon
    Shell_NotifyIcon(NIM_DELETE, &nidApp);
#else
    // Linux specific code
    start_service();
#endif

    return 0;
}

#ifdef _WIN32

LRESULT CALLBACK WindowProc(HWND hwnd, UINT uMsg, WPARAM wParam, LPARAM lParam)
{
    switch (uMsg)
    {
    case WM_USER + 1: // Tray icon message
        switch (LOWORD(lParam))
        {
        case WM_RBUTTONUP: // Right-click on the tray icon
            POINT pt;
            GetCursorPos(&pt);
            ShowContextMenu(hwnd, pt);
            break;
        }
        break;

    case WM_COMMAND: // Context menu command
        switch (LOWORD(wParam))
        {
        case 1: // Show/Hide console option
            ToggleConsoleVisibility();
            break;

        case 2: // Exit option
            DestroyWindow(hwnd);
            break;
        }
        break;

    case WM_DESTROY: // Window destroyed
        PostQuitMessage(0);
        break;

    default:
        return DefWindowProc(hwnd, uMsg, wParam, lParam);
    }

    return 0;
}

void ShowContextMenu(HWND hwnd, POINT pt)
{
    HMENU hMenu = CreatePopupMenu();
    InsertMenu(hMenu, -1, MF_BYPOSITION | MF_STRING, 1, _T("Show/Hide Console"));
    InsertMenu(hMenu, -1, MF_BYPOSITION | MF_SEPARATOR, 0, NULL);
    InsertMenu(hMenu, -1, MF_BYPOSITION | MF_STRING, 2, _T("Exit"));

    SetForegroundWindow(hwnd); // Set focus to the window to capture menu events

    TrackPopupMenu(hMenu, TPM_LEFTALIGN | TPM_RIGHTBUTTON, pt.x, pt.y, 0, hwnd, NULL);

    DestroyMenu(hMenu);
}

void ToggleConsoleVisibility()
{
    HWND consoleWindow = GetConsoleWindow();
    if (consoleWindow != NULL)
    {
        isConsoleVisible = !isConsoleVisible;
        ShowWindow(consoleWindow, isConsoleVisible ? SW_SHOW : SW_HIDE);
    }
}

#endif
