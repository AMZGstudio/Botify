#include "config_controller.hpp"

const std::string ConfigController::config_file_path = "config.ini";

bool ConfigController::read_config_file(std::string& username, std::string& password, std::string& service_ID)
{
    mINI::INIFile file(config_file_path);
    mINI::INIStructure ini;

    file.read(ini);

    bool is_successful = true;    
    if (ini.has("config"))
    {
        if (ini["config"].has("username")) username = ini["config"]["username"]; else is_successful = false;
        if (ini["config"].has("password")) password = ini["config"]["password"]; else is_successful = false;
        if (ini["config"].has("service_communication_id")) service_ID = ini["config"]["service_communication_id"]; else is_successful = false;
    }
    else is_successful = false;
    
    return is_successful;
}

bool ConfigController::save_username_and_pass_in_config(const std::string& username, const std::string& password)
{
    mINI::INIFile file(config_file_path);
    mINI::INIStructure ini;

    file.read(ini);

    ini["config"]["username"] = username;
    ini["config"]["password"] = password;
    
    file.write(ini, true);

    return true;
}

void ConfigController::save_service_id(const std::string& id)
{
    mINI::INIFile file(config_file_path);
    mINI::INIStructure ini;

    file.read(ini);

    ini["config"]["service_communication_id"] = id;
    
    file.write(ini, true);
}