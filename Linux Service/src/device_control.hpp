#pragma once
#include <string>

class DeviceControl
{
public:
    DeviceControl();

    // Pretend this does something on the device;
    static void perform_action(const std::string& action_name);
};