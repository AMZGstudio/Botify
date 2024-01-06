#pragma once
#include <string>
#include "../lib/nlohmann/json.hpp"
#include "server.hpp"

class DeviceControl
{
public:
    DeviceControl();

    // Pretend this does something on the device;
    static void perform_action(const std::string& action_name, nlohmann::json parameters);

    static std::string perform_query(const std::string& query_name, nlohmann::json parameters);

    static void listen_for_triggers(const std::string& trigger_name, Server& server, bool& abort);
};