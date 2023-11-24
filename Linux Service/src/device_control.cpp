#include "device_control.hpp"
#include <unistd.h>
#include <thread>
#include <iostream>
#include "logger.hpp"
#include "config_controller.hpp"

void start_program(const std::string& path)
{
    // Execute the path using system()
    system(path.c_str());
}

void DeviceControl::perform_action(const std::string& action_name)
{
    Log::message("Performing action: "+action_name);
    
    std::string path = ConfigController::get_running_path_for_action(action_name);
    if (path.length() > 0)
    {
        std::thread t(start_program, path);
        t.detach();
    }
}