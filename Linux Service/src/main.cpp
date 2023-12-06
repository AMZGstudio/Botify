#include <iostream>
#include "server.hpp"
#include "config_controller.hpp"
#include "logger.hpp"
#include "device_control.hpp"

/*
Programs:
/bin/gnome-calculator 
/bin/google-chrome 

*/

int main() 
{
    std::cout << "Linux Botify Service running...\n\n";
    
    // read config file
    std::string username = "";
    std::string password = "";
    std::string service_id = "";

    Log::message("Reading from config file... ");
    bool variables_exist = ConfigController::read_config_file(username, password, service_id);

    // get username and pass if that doesn't already exist
    if (!variables_exist) {
        Log::message("Didn't find username, password, and communication_ID.");

        std::cout << "Enter your username: ";
        std::cin >> username;

        std::cout << "Enter your password: ";
        std::cin >> password;

        Log::message("Saving username and password in config file.");
        ConfigController::save_username_and_pass_in_config(username, password);
    }

    std::string ip;
    int port;

    ConfigController::get_server_addr(ip, port);
    Server server(ip, port, service_id, username, password);
    server.start_server_thread();

    while (true) 
    {   
        Log::message("Listening on device for events...");

        // create a thread to listen for triggers listen_for_triggers
        std::thread listen_for_triggers_thread(DeviceControl::listen_for_triggers, "onSongChange", std::ref(server));
        listen_for_triggers_thread.detach();
        
        std::string command;
        std::cin >> command;

        if (command == "exit") {
            exit(0);
        }
    }
}
