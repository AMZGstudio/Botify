#include <iostream>
#include "logger.hpp"
#include <string>
#include <array>
#include <memory>
#include <stdio.h>
#include <stdexcept>
#ifdef _WIN32
    #include <windows.h>
    #include <tchar.h>
    #include <pdh.h>
    #include <pdhmsg.h>
#else
    #include <X11/Xlib.h>
    #include <X11/Xutil.h>
    #include <unistd.h>
#endif


class ExternalCalls {
public:
    virtual std::string getCurrentSong() const = 0; // Pure virtual function
    virtual void autoClicker(int x, int y, int clicks) const = 0; // Pure virtual function
    virtual int getBattaryLevel() const = 0; // Pure virtual function
    virtual int getCpuUsage() const = 0; // Pure virtual function
    virtual int getRamUsage() const = 0; // Pure virtual function
};

class WindowsCalls : public ExternalCalls {
public:
#ifdef _WIN32
    std::string getCurrentSong() const override {

        HWND hwnd = FindWindowA("SpotifyMainWindow", NULL);
        if (hwnd == NULL) {
            //Log::message("Spotify is not running.");
            return "";
        }

        char title[256];
        GetWindowTextA(hwnd, title, sizeof(title));

        std::string song = title;
        if (song == "Spotify") {
            //Log::message("No song is currently playing.");
            return "";
        }

        return song;
    }

    void autoClicker(int x, int y, int clicks) const override {
        for (int i = 0; i < clicks; i++) {
            SetCursorPos(x, y);
            mouse_event(MOUSEEVENTF_LEFTDOWN, x, y, 0, 0);
            mouse_event(MOUSEEVENTF_LEFTUP, x, y, 0, 0);
            Sleep(100);
        }
    }

    void moveMouse(int x, int y) const {
        SetCursorPos(x, y);
    }

    int getBattaryLevel() const override {
        // use the BatteryLifePercent function to get the battery status
        SYSTEM_POWER_STATUS status;
        return -1;
        //int result = static_cast<int>(status.BatteryLifePercent);
        //return result;
    }

    int getCpuUsage() const override {
        PDH_HQUERY cpuQuery;
        PDH_HCOUNTER cpuTotal;
        PDH_FMT_COUNTERVALUE counterVal;

        PdhOpenQuery(NULL, NULL, &cpuQuery);
        PdhAddCounter(cpuQuery, (LPCWSTR)"\\Processor(_Total)\\% Processor Time", NULL, &cpuTotal);
        PdhCollectQueryData(cpuQuery);

        Sleep(1000);

        PdhCollectQueryData(cpuQuery);
        PdhGetFormattedCounterValue(cpuTotal, PDH_FMT_DOUBLE, NULL, &counterVal);

        PdhCloseQuery(cpuQuery);

        return static_cast<int>(counterVal.doubleValue);
    }

    int getRamUsage() const override {
        MEMORYSTATUSEX statex;
        statex.dwLength = sizeof(statex);
        GlobalMemoryStatusEx(&statex);

        DWORDLONG totalPhysMem = statex.ullTotalPhys;
        DWORDLONG physMemUsed = totalPhysMem - statex.ullAvailPhys;

        return static_cast<int>((physMemUsed * 100) / totalPhysMem);
    }
#else
    std::string getCurrentSong() const override {
		// Windows-specific implementation here
		Log::message("Windows-specific implementation here");
		return "Windows Song";
	}

    void autoClicker(int x, int y, int clicks) const override {
		// Windows-specific implementation here
		Log::message("Windows-specific implementation here");
	}

    int getBattaryLevel() const override {
        // Windows-specific implementation here
        Log::message("Windows-specific implementation here");
        return 0;
    }

    int getCpuUsage() const override {
        // Windows-specific implementation here
        Log::message("Windows-specific implementation here");
        return 0;
    }

    int getRamUsage() const override {
        // Windows-specific implementation here
        Log::message("Windows-specific implementation here");
        return 0;
    }
#endif
};

class LinuxCalls : public ExternalCalls {
public:
#ifdef _WIN32
    std::string getCurrentSong() const override {
		// Linux-specific implementation here
		Log::message("Linux-specific implementation here");
		return "Linux Song";
	}

	void autoClicker(int x, int y, int clicks) const override {
		// Linux-specific implementation here
		Log::message("Linux-specific implementation here");
	}

    int getBattaryLevel() const override {
        // Linux-specific implementation here
        Log::message("Linux-specific implementation here");
        return 0;
    }

    int getCpuUsage() const override {
        // Linux-specific implementation here
        Log::message("Linux-specific implementation here");
        return 0;
    }

    int getRamUsage() const override {
        // Linux-specific implementation here
        Log::message("Linux-specific implementation here");
        return 0;
    }


#else
    std::string getCurrentSong() const override {
        return "Linux Simple Song";
    }

    void autoClicker(int x, int y, int clicks) const override {
        Display *display = XOpenDisplay(NULL);

        if(display == NULL) {
            fprintf(stderr, "Error: Unable to open display\n");
            exit(EXIT_FAILURE);
        }

        Window root = DefaultRootWindow(display);

        for (int i = 0; i < clicks; i++) {
            XEvent event;
            memset(&event, 0x00, sizeof(event));

            event.type = ButtonPress;
            event.xbutton.button = 1;
            event.xbutton.same_screen = True;
            event.xbutton.x = x;
            event.xbutton.y = y;

            XQueryPointer(display, root, &event.xbutton.root, &event.xbutton.window, &event.xbutton.x_root, &event.xbutton.y_root, &event.xbutton.x, &event.xbutton.y, &event.xbutton.state);

            event.xbutton.subwindow = event.xbutton.window;

            while(event.xbutton.subwindow) {
                event.xbutton.window = event.xbutton.subwindow;
                XQueryPointer(display, event.xbutton.window, &event.xbutton.root, &event.xbutton.subwindow, &event.xbutton.x_root, &event.xbutton.y_root, &event.xbutton.x, &event.xbutton.y, &event.xbutton.state);
            }

            if(XSendEvent(display, PointerWindow, True, 0xfff, &event) == 0) fprintf(stderr, "Error\n");

            XFlush(display);

            usleep(100000);

            event.type = ButtonRelease;
            event.xbutton.state = 0x100;

            if(XSendEvent(display, PointerWindow, True, 0xfff, &event) == 0) fprintf(stderr, "Error\n");

            XFlush(display);

            usleep(100000);
        }
    }

    int getBattaryLevel() const override {
        // call this command line command to get the battery level
        // first we need to identify the directory is BAT0 or BAT1
        std::string command = "ls /sys/class/power_supply/";
        std::string result = exec(command.c_str());
        std::string batteryDirectory = "";

        if (result.find("BAT0") != std::string::npos) {
            batteryDirectory = "BAT0";
        } else if (result.find("BAT1") != std::string::npos) {
            batteryDirectory = "BAT1";
        } else {
            return 0;
        }

        // now we can get the battery level
        command = "cat /sys/class/power_supply/"+batteryDirectory+"/capacity";
        result = exec(command.c_str());
        return std::stoi(result);
    }

    int getCpuUsage() const override {
        std::string line;
        std::ifstream statStream("/proc/stat");
        getline(statStream, line);
        size_t previdle, prevtotal, idle, total;
        sscanf(line.c_str(), "cpu  %*d %*d %*d %lu %*d %*d %*d %*d %*d", &previdle, &prevtotal);

        usleep(100000);

        statStream.seekg(0);
        getline(statStream, line);
        sscanf(line.c_str(), "cpu  %*d %*d %*d %lu %*d %*d %*d %*d %*d", &idle, &total);

        return static_cast<int>(100 * ((total - prevtotal) - (idle - previdle)) / (total - prevtotal));
    }

    int getRamUsage() const override {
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
private:
    std::string exec(const char* cmd) const {
        std::array<char, 128> buffer;
        std::string result;
        std::unique_ptr<FILE, decltype(&pclose)> pipe(popen(cmd, "r"), pclose);
        if (!pipe) {
            throw std::runtime_error("popen() failed!");
        }
        while (fgets(buffer.data(), buffer.size(), pipe.get()) != nullptr) {
            result += buffer.data();
        }
        return result;
    }
#endif
};

class LinuxTerminalCalls : public ExternalCalls {
public:
    std::string getCurrentSong() const override {
        // Linux Terminal-specific implementation here
        Log::message("Linux Terminal-specific implementation here");
        return "Linux Terminal Song";
    }
};