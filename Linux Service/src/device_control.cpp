#include "device_control.hpp"
#include <unistd.h>

#include <iostream>
#include "logger.hpp"
#include "config_controller.hpp"

void DeviceControl::perform_action(const std::string& action_name)
{
    Log::message("Performing action: "+action_name);
    
    std::string path = ConfigController::get_running_path_for_action(action_name);
    if (path.length() > 0)
    {
        // Execute the path using system()
        system(path.c_str());
    }
}