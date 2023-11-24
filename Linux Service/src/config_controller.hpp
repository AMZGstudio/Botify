#pragma once
#include <string>
#include <vector>
#include "../lib/mINI/ini.h"

class ConfigController
{
private:
    static const std::string config_file_path;
    

public:
     // returns true if it was successfully able to read everything
    static bool read_config_file(std::string& username, std::string& password, std::string& service_ID);

    static bool save_username_and_pass_in_config(const std::string& username, const std::string& password);

    static std::vector<std::string> get_all_supported_actions();

    static std::string get_running_path_for_action(const std::string& action_name);

    static void save_service_id(const std::string& id);

    static void get_server_addr(std::string& ip_address, int& port);
};