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
#include "external_calls.hpp"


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
    Log::message("Performing action: "+action_name);
    
    if (action_name == "start")
    {
        std::string path = parameters["programPath"];

        if (path.length() > 0)
        {
            std::thread t(start_program, path);
            t.detach();
        }
    }
    if (action_name == "pressKey")
    {

    }
}

std::string DeviceControl::perform_query(const std::string& query_name, nlohmann::json parameters)
{
    ExternalCalls* external_calls;
#ifdef _WIN32
    external_calls = new WindowsCalls();
#else
    external_calls = new LinuxCalls();
#endif
    Log::message("Performing query: "+query_name);
    std::cout << "Parameters: " << parameters << std::endl;
    
    if (query_name == "isRunning")
    {
        std::string search_item = parameters["programName"];
        std::string search_string = "if pgrep -i \""+search_item+"\" >/dev/null; then echo \"true\"; else echo \"false\"; fi";
        Log::message("Running this command: "+search_string);
        std::string value = execute_with_output(search_string.c_str());
        
        value.pop_back();
        Log::message("The response is: "+value);
        return value;
    }

    if (query_name == "currentlyPlaying")
    {
        std::string value = execute_with_output("lib/sp/get_current_song.sh");
        value.pop_back();
        return value;
    }
    return "";

    if (query_name == "autoClick")
    {
        external_calls->autoClicker(parameters["x"], parameters["y"], parameters["clicks"]);
    }

    if (query_name == "getBattaryLevel")
    {

        int result =  external_calls->getBattaryLevel();

        // convert the int to a string
        std::string value = std::to_string(result);
        return value;
    }

    if (query_name == "getCpuUsage")
    {
        int result =  external_calls->getCpuUsage();

        // convert the int to a string
        std::string value = std::to_string(result);
        return value;
    }

    if (query_name == "getRamUsage")
    {
        int result =  external_calls->getRamUsage();

        // convert the int to a string
        std::string value = std::to_string(result);
        return value;
    }
}

void DeviceControl::listen_for_triggers(const std::string& trigger_name, Server& server)
{
    Log::message("Listening for trigger: "+trigger_name);
    ExternalCalls* external_calls;
    // values array
    std::vector<std::string> values;
    // find out which system we are on
    #ifdef _WIN32
        external_calls = new WindowsCalls();
    #else
        external_calls = new LinuxCalls();
    #endif

    std::vector<uint8_t> bytes;
    nlohmann::json json;
    
    if (trigger_name == "onSongChange")
    {
        std::string current_song = external_calls->getCurrentSong();
        if (current_song.length() > 0)
        {
            current_song.pop_back();
        }

        std::string last_song = current_song;
        while (true)
        {
            current_song = external_calls->getCurrentSong();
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
    // a testing trigger that just every 5 seconds sends a trigger
    else if (trigger_name == "testingTrigger")
    {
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
    }
}