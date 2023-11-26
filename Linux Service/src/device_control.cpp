#include <unistd.h>
#include <thread>
#include <iostream>
#include "logger.hpp"
#include "device_control.hpp"
#include "config_controller.hpp"

void start_program(const std::string& path)
{
    // Execute the path using system()
    system(path.c_str());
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

nlohmann::json DeviceControl::perform_query(const std::string& query_name, nlohmann::json parameters)
{
    Log::message("Performing query: "+query_name);
    std::cout << "Parameters: " << parameters << std::endl;
    
    if (query_name == "isRunning")
    {
        
    }

    return nlohmann::json();
}
