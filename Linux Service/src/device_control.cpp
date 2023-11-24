#include "device_control.hpp"
#include <unistd.h>

#include <iostream>

void DeviceControl::perform_action(const std::string& action_name)
{
    if (action_name == "startCalc")
    {
        // Replace "gnome-calculator" with the command you want to run
        const char* command = "/bin/gnome-calculator";
        
        // Execute the command using system()
        system(command);
    }

    if (action_name == "minimize")
    {
        // Replace "gnome-calculator" with the command you want to run
        const char* command = "/bin/gnome-calculator";
        
        // Execute the command using system()
        system(command);
    }

    else if (action_name == "startChrome")
    std::cout << "starting chrome..." << std::endl;
}