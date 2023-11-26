#include "config_controller.hpp"
#include "../lib/nlohmann/json.hpp"
#include <fstream>
#include <iostream>
#include "logger.hpp"

const std::string ConfigController::config_file_path = "config.json";

bool ConfigController::read_config_file(std::string& username, std::string& password, std::string& service_ID) {
    // Read from the config file
    std::ifstream file(config_file_path);
    if (!file.is_open()) {
        return false; // File not found or unable to open
    }

    // Parse the JSON content
    try {
        nlohmann::json json_data;
        file >> json_data;

        // Check if the keys exist in the JSON object
        if (json_data["user"].contains("username") && json_data["user"].contains("password") && json_data.contains("service_communication_id")) {
            // Set the variables to the corresponding values
            username = json_data["user"]["username"];
            password = json_data["user"]["password"];
            service_ID = json_data["service_communication_id"];

            return true; // All keys found and values set
        } else {
            return false; // One or more keys are missing
        }
    } catch (const std::exception& e) {
        Log::error(e.what(), __LINE__);
        // Error while parsing JSON
        return false;
    }
}

bool ConfigController::save_username_and_pass_in_config(const std::string& username, const std::string& password)
{
   // Read existing JSON content or create an empty JSON object
    nlohmann::json json_data;
    std::ifstream file(config_file_path);
    if (file.is_open()) {
        try {
            file >> json_data;
        } catch (const std::exception& e) {
            // Error while reading JSON, continue with an empty JSON object
        }
    }

    // Update the JSON object with new username and password
    json_data["user"]["username"] = username;
    json_data["user"]["password"] = password;

    // Write the updated JSON content back to the file
    std::ofstream outfile(config_file_path);
    if (outfile.is_open()) {
        outfile << std::setw(4) << json_data << std::endl; // Pretty-print JSON with indentation
        return true; // Successfully saved username and password
    } else {
        return false; // Unable to open or write to the file
    }
}

void ConfigController::save_service_id(const std::string& id) {
    // Read existing JSON content or create an empty JSON object
    nlohmann::json json_data;
    std::ifstream file(config_file_path);
    if (file.is_open()) {
        try {
            file >> json_data;
        } catch (const std::exception& e) {
            // Error while reading JSON, continue with an empty JSON object
        }
    }

    // Update the JSON object with the new service ID
    json_data["service_communication_id"] = id;

    // Write the updated JSON content back to the file
    std::ofstream outfile(config_file_path);
    if (outfile.is_open()) {
        outfile << std::setw(4) << json_data << std::endl; // Pretty-print JSON with indentation
    } else {
        // Unable to open or write to the file
        // Consider handling this case (logging, error reporting, etc.)
    }
}
/*
std::string ConfigController::get_running_path_for_action(const std::string& action_name)
{
    // Read from the config file
    std::ifstream file(config_file_path);
    if (!file.is_open()) {
        return ""; // File not found or unable to open
    }

    // Parse the JSON content
    try {
        nlohmann::json json_data;
        file >> json_data;
        return json_data["actions"][action_name]["path"];

    } catch (const std::exception& e) {
        Log::error(e.what(), __LINE__);
        return "";
    }
}
*/
void ConfigController::get_server_addr(std::string& ip_address, int& port)
{
    // Read from the config file
    std::ifstream file(config_file_path);
    if (!file.is_open()) {
        return; // File not found or unable to open
    }

    // Parse the JSON content
    try {
        nlohmann::json json_data;
        file >> json_data;
        ip_address = json_data["server"]["ip"];
        port = json_data["server"]["port"];

    } catch (const std::exception& e) {
        Log::error(e.what(), __LINE__);
        return;
    }
}

nlohmann::json ConfigController::get_all_supported_actions()
{
    // Read from the config file
    std::ifstream file(config_file_path);
    if (!file.is_open()) {
        return {}; // File not found or unable to open
    }

    // Parse the JSON content
    try {
        nlohmann::json json_data;
        file >> json_data;
        
        //std::vector<std::string> supported_actions;

        // Check if "actions" key exists
        /*if (json_data.find("actions") != json_data.end()) {
            // Iterate through each action and add its key to the vector
            for (auto& [key, value] : json_data["actions"].items()) {
                supported_actions.push_back(key);
            }
        }*/
        return json_data["actions"];

        //return supported_actions;

    } catch (const std::exception& e) {
        Log::error(e.what(), __LINE__);
        return {};
    }
}

nlohmann::json ConfigController::get_all_supported_queries()
{
    // Read from the config file
    std::ifstream file(config_file_path);
    if (!file.is_open()) {
        return nlohmann::json(); // File not found or unable to open
    }

    try {
        nlohmann::json json_data;
        file >> json_data;
        
        return json_data["queries"];

    } catch (const std::exception& e) {
        Log::error(e.what(), __LINE__);
        return nlohmann::json();
    }
}
