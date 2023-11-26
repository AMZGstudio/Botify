#pragma once
#include <string>
#include "../lib/nlohmann/json.hpp"

class DeviceControl
{
public:
    DeviceControl();

    // Pretend this does something on the device;
    static void perform_action(const std::string& action_name, nlohmann::json parameters);

    static nlohmann::json perform_query(const std::string& query_name, nlohmann::json parameters);
};