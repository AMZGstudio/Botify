#ifdef _WIN32
    #include <winsock2.h>
    #include <windows.h>
    #define sleep(x) Sleep(x * 1000)
#else
    #include <unistd.h>
#endif
#include <thread>
#include <iostream>
#include "logger.hpp"
#include "device_control.hpp"
#include "config_controller.hpp"
#include "system_calls.hpp"


void start_program(const std::string& path)
{
    // Execute the path using system()
    system(path.c_str());
}

std::string execute_with_output(const char* cmd) {
    std::array<char, 128> buffer;
    std::string result;
    #ifdef _WIN32
        std::unique_ptr<FILE, decltype(&_pclose)> pipe(_popen(cmd, "r"), _pclose);
    #else
        std::unique_ptr<FILE, decltype(&pclose)> pipe(popen(cmd, "r"), pclose);
    #endif
    if (!pipe) {
        throw std::runtime_error("popen() failed!");
    }
    while (fgets(buffer.data(), buffer.size(), pipe.get()) != nullptr) {
        result += buffer.data();
    }
    return result;
}


void DeviceControl::perform_action(const std::string& action_name, nlohmann::json parameters)
{
    SystemCalls system_calls;
    
    if (action_name == "start")
    {
        std::string path = parameters["programPath"];

        if (path.length() > 0)
        {
            std::thread t(start_program, path);
            t.detach();
        }
    }
    if (action_name == "createImage")
    {
        Log::message("Creating image");
        std::string path = parameters["path"];
        std::string text = parameters["text"];
        int width;
        int height;
        try
        {
            width = parameters["width"];
            height = parameters["height"];  
        }
        catch(const std::exception& e)
        {
            // he might have not passed the width and height so we set them to default
            width = 1600;
            height = 900;
        }
        
        system_calls.createImg(path.c_str(), text, width, height);
    }
    
    if (action_name == "openUrl")
    {
        std::string link = parameters["link"];
        if (!link.empty())
        {
            system_calls.openUrlInBrowser(link);
        }
    }
    if (action_name == "minimizeAllWindows")
    {
        system_calls.minimizeAllWindows();
    }
    if (action_name == "changeBackground")
    {
        std::string path = parameters["path"];
        system_calls.changeBackground(path);
    }
    if (action_name == "showMessage")
    {
        std::string title = parameters["title"];
        std::string message = parameters["message"];
        system_calls.showMessage(title, message);
    }
}

std::string DeviceControl::perform_query(const std::string& query_name, nlohmann::json parameters)
{
    SystemCalls system_calls;
    Log::message("Performing query: "+query_name);
    
    if (query_name == "isRunning")
    {   
        bool value = system_calls.isProgramRunning(parameters["programName"]);
        
        return value ? "true" : "false";
        
    }

    if (query_name == "currentlyPlaying")
    {
        std::string value = execute_with_output("lib/sp/get_current_song.sh");
        value.pop_back();
        return value;
    }

    if (query_name == "autoClick")
    {
        system_calls.autoClicker(parameters["x"], parameters["y"], parameters["clicks"]);
    }

    if (query_name == "getBatteryLevel")
    {
        Log::message("Getting battery level");
        int result = system_calls.getBatteryLevel();
        Log::message("Battery level: "+std::to_string(result));
        
        // convert the int to a string
        std::string value = std::to_string(result);
        Log::message(value);

        return value;
    }

    if (query_name == "getCpuUsage")
    {
        int result =  system_calls.getCpuUsage();

        // convert the int to a string
        std::string value = std::to_string(result);
        return value;
    }

    if (query_name == "getRamUsage")
    {
        int result =  system_calls.getRamUsage();

        // convert the int to a string
        std::string value = std::to_string(result);
        return value;
    }

    // TODO: if computer is on light mode or dark mode
    return "";
}

void DeviceControl::listen_for_triggers(const std::string& trigger_name, Server& server)
{
    SystemCalls system_calls;
    // values array
    std::vector<std::string> values;

    std::vector<uint8_t> bytes;
    nlohmann::json json;
    
    if (trigger_name == "onSongChange")
    {
        std::string current_song = system_calls.getCurrentSong();
        if (current_song.length() > 0)
        {
            current_song.pop_back();
        }

        std::string last_song = current_song;
        while (true)
        {
            current_song = system_calls.getCurrentSong();
            if (current_song.length() > 0)
            {
                current_song.pop_back();
            }
            /* (current_song != last_song)
            {*/
                Log::message("Song changed from "+last_song+" to "+current_song);
                last_song = current_song;

                // the json looks like this: {"triggerName": "onSongChange", "values": ["song name"]}
                json["triggerName"] = trigger_name;
                // set the values array
                values.clear();
                values.push_back(current_song);
                json["values"] = values;

                // Send the trigger to the server                
                server.send_trigger(json);
            /*}*/
            sleep(1);
        }
    }
    else if (trigger_name == "onAltYPressed")
    {
        while (true)
        {
            if (system_calls.listenForAltY())
            {
                json["triggerName"] = trigger_name;
                values.clear();
                json["values"] = values;

                server.send_trigger(json);
            }
            sleep(1);
        }
    }
    // a testing trigger that just every 5 seconds sends a trigger
    else if (trigger_name == "testingTrigger")
    {
        /*
        while (true)
        {
            // the json looks like this: {"triggerName": "testingTrigger", "values":["test"]}
            json["triggerName"] = trigger_name;
            // set the values array
            values.clear();
            values.push_back("test");
            json["values"] = values;

            // Send the trigger to the server
            server.send_trigger(json);
            sleep(5);

        }
        */
    }
}