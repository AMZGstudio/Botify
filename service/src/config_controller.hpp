#pragma once
#include <string>
#include <vector>
#define JSON_IMPLEMENTATION
#include "json.hpp"

class ConfigController
{
private:
    static const std::string config_file_path;
    

public:
    // returns true if it was successfully able to read everything
    static bool read_username_password_communication_id(std::string& username, std::string& password, std::string& service_ID);

    static bool get_server_addr(std::string& ip_address, int& port);

    static bool check_config_validity();

    static void save_service_id(const std::string& id);

    static bool save_username_and_pass_in_config(const std::string& username, const std::string& password);

    static bool save_ip_port(const std::string& ip, const int port);

    //static std::string get_running_path_for_action(const std::string& action_name);
public:

    // get all the supported queries
    static nlohmann::json get_all_supported_queries();
    
    // get all the supported actions
    static nlohmann::json get_all_supported_actions();

    // get all the supported triggers
    static nlohmann::json get_all_supported_triggers();
};

