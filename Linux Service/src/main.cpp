#include <iostream>
#include "server.hpp"
#include "config_controller.hpp"

int main() 
{
    std::cout << "Welcome to the Linux Botify Service!" << std::endl;
    
    // read config file
    std::string username = "";
    std::string password = "";
    std::string service_id = "";
    bool is_successful = ConfigController::read_config_file(username, password, service_id);

    // start pairing sequence
    if (!is_successful) {
        std::cout << "Enter your username: ";
        std::cin >> username;

        std::cout << "Enter your password: ";
        std::cin >> password;

        ConfigController::save_username_and_pass_in_config(username, password);
    }

    // establish connection to the server
    // main thread will listen for commands and dispatch them to the sender.
    // create the portal to communicate to the server with.

    Server server("127.0.0.1", 9090, "", username, password);
    server.start_server_thread();

    while (true) 
    {
        std::string command;
        std::cin >> command;

        if (command == "exit") {
            exit(0);
        }
    }
}