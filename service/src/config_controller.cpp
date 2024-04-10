#include "config_controller.hpp"
#include "../lib/nlohmann/json.hpp"
#include <fstream>
#include <iostream>
#include <filesystem>
#include <regex>
#include "logger.hpp"

const std::string ConfigController::config_file_path = "config.json";

bool ConfigController::read_username_password_communication_id(std::string& username, std::string& password, std::string& service_ID) {
    // Read from the config file
    std::ifstream file(config_file_path);
    if (!file.is_open()) {
        return false; // File not found or unable to open
    }

    // read the file
    std::string file_contents;
    std::string line;
    while (std::getline(file, line)) {
		file_contents += line;
	}

    // Parse the JSON content
    try {
        nlohmann::json json_data;
        
        // take the file contents and parse it
        json_data = nlohmann::json::parse(file_contents);

        // get the username, password, and service ID
        username = json_data["user"]["username"];
        password = json_data["user"]["password"];

        try {
            service_ID = json_data["communication_id"];
        }
        catch (const std::exception& e) {
			// Error while reading JSON, continue with an empty JSON object
            // one the first time connecting or after a server reset this should not be avilable so this is actually okay
            // message that we dont have a communication_id
            Log::message("No service communication ID found in config file.");
        }
        return true; // Successfully read username and password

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

bool ConfigController::save_ip_port(const std::string& ip, const int port) {
    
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
    json_data["server"]["ip"] = ip;
    json_data["server"]["port"] = port;

    // Write the updated JSON content back to the file
    std::ofstream outfile(config_file_path);
    if (outfile.is_open()) {
        outfile << std::setw(4) << json_data << std::endl; // Pretty-print JSON with indentation
        return true; // Successfully saved username and password
    } else {
        return false; // Unable to open or write to the file
    }
}

bool ConfigController::check_config_validity() {
    // Read from the config file
    std::ifstream file(config_file_path);
    if (!file.is_open()) {
        return false; // File not found or unable to open
    }

    // read the file
    std::string file_contents;
    std::string line;
    while (std::getline(file, line)) {
		file_contents += line;
	}

        
    // Local functions for IP and port validation
    auto isValidIP = [](const std::string& ip) {
        // Regular expression for a simple IP address validation
        std::regex ipPattern("^\\b(?:\\d{1,3}\\.){3}\\d{1,3}\\b");
        return std::regex_match(ip, ipPattern);
    };

    auto isValidPort = [](int port) {
        // Assuming a valid port range, e.g., 1 to 65535
        return (port >= 1 && port <= 65535);
    };


    // Parse the JSON content
    try {
        nlohmann::json json_data;
        
        // take the file contents and parse it
        json_data = nlohmann::json::parse(file_contents);
        
        try {
            if (!json_data.contains("server")) {
                return true;
            }

            std::string ip = json_data["server"]["ip"];
            int port = json_data["server"]["port"];

            if (isValidIP(ip) && isValidPort(port)) {
                return true;
            }
            return false;
        }

        catch (const std::exception& e) {
			// Error while reading JSON, continue with an empty JSON object
            // one the first time connecting or after a server reset this should not be avilable so this is actually okay
            // message that we dont have a communication_id
            Log::message("No IP or Port found in config file");
            return true;
        }

        return true; // Successfully read username and password

    } catch (const std::exception& e) {
        Log::error(e.what(), __LINE__);
        // Error while parsing JSON
        return false;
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
    json_data["communication_id"] = id;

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

bool ConfigController::get_server_addr(std::string& ip_address, int& port)
{
    // Read from the config file
    std::ifstream file(config_file_path);
    if (!file.is_open()) {
        return false; // File not found or unable to open
    }

    // read the file
    std::string file_contents;
    std::string line;
    while (std::getline(file, line)) {
        file_contents += line;
    }

    // Parse the JSON content
    try {
        nlohmann::json json_data;
        
        // parse the file contents
        json_data = nlohmann::json::parse(file_contents);

        ip_address = json_data["server"]["ip"];
        port = json_data["server"]["port"];

    } catch (const std::exception& e) {
        Log::error(e.what(), __LINE__);
        return false;
    }

    return true;
}

nlohmann::json ConfigController::get_all_supported_actions()
{
    nlohmann::json actions;

    // TODO: actions["autoClick"]["params"] = nlohmann::json::array({"xCoord", "yCoord", "delay"});
    // TODO: actions["moveMouse"]["params"] = nlohmann::json::array({"xCoord", "yCoord"});
    // TODO: actions["pressKey"]["params"] = nlohmann::json::array({"keycode"});
    
    actions["start"]["params"] = nlohmann::json::array({"programPath"});
    actions["createImage"]["params"] = nlohmann::json::array({"path", "text", "width", "height"});
    actions["openUrl"]["params"] = nlohmann::json::array({"link"});
    actions["minimizeAllWindows"]["params"] = nlohmann::json::array();
    actions["changeBackground"]["params"] = nlohmann::json::array({"path"});
    actions["showMessage"]["params"] = nlohmann::json::array({"title", "message"});

    return actions;
}

nlohmann::json ConfigController::get_all_supported_queries()
{
    nlohmann::json queries;

    queries["currentlyPlaying"]["params"] = nlohmann::json::array();
    queries["currentlyPlaying"]["return"] = "bool";

    queries["getBatteryLevel"]["params"] = nlohmann::json::array();
    queries["getBatteryLevel"]["return"] = "int";

    queries["getCpuUsage"]["params"] = nlohmann::json::array();
    queries["getCpuUsage"]["return"] = "int";

    queries["getRamUsage"]["params"] = nlohmann::json::array();
    queries["getRamUsage"]["return"] = "int";

    queries["isRunning"]["params"] = nlohmann::json::array({"programName"});
    queries["isRunning"]["return"] = "bool";

    return queries;
}

nlohmann::json ConfigController::get_all_supported_triggers()
{
    nlohmann::json triggers;

    //triggers["onGPSLocationUpdated"]["values"] = nlohmann::json::array({"string", "string"});
    //triggers["onSongChange"]["values"] = nlohmann::json::array({"string"});
    //triggers["testingTrigger"]["values"] = nlohmann::json::array({"string"});
    triggers["onAltYPressed"]["values"] = nlohmann::json::array();

    return triggers;
}
