#include "start_service.hpp"

void start_service() {
    // for testing create a new SystemCalls
    // SystemCalls system_calls;
    
    std::cout << "Botify Service running...\n\n";
    
    // read config file
    std::string username = "";
    std::string password = "";
    std::string service_id = "";

    Log::message("Checking validity of config file...");
    //bool is_valid = ConfigController::check_config_validity();
    
    //if (!is_valid) {
    //    Log::message("The config file does not contain valid information (possibly missing IP/Port)");
    //    return;
    //}

    Log::message("Reading from config file... ");
    bool user_variables_exist = ConfigController::read_username_password_communication_id(username, password, service_id);

    // get username and pass if that doesn't already exist
    if (!user_variables_exist) {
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

    bool server_variables_exist = ConfigController::get_server_addr(ip, port);

    // get username and pass if that doesn't already exist
    if (!server_variables_exist) {
        Log::message("Didn't find IP/Port");

        std::cout << "Enter IP: ";
        std::cin >> ip;
        
        std::string port_string;
        std::cout << "Enter your port: ";
        std::cin >> port_string;
        port = stoi(port_string);

        Log::message("Saving username and password in config file.");
        ConfigController::save_ip_port(ip, port);
    }

    Server server(ip, port, service_id, username, password);


    // if the server is not connected, then don't listen for triggers and wait 1 second
    while (!server.is_connected()) {
        Log::message("Waiting for server to connect...");
        
    }
    Log::message("Server connected.");

    // this also contains actions performed by the service, such as listening for triggers
    server.start_server_thread();
    std::thread testing_trigger(DeviceControl::listen_for_triggers, "testingTrigger", std::ref(server));
    std::thread key_pressed_trigger(DeviceControl::listen_for_triggers, "altYPressed", std::ref(server));
    
    testing_trigger.detach();
    key_pressed_trigger.detach();
    std::thread listen_for_triggers_thread(DeviceControl::listen_for_triggers, "altYPressed", std::ref(server));
    listen_for_triggers_thread.detach();
    
    while (true) 
    {
        std::string command;
        std::cin >> command;

        if (command == "exit") {
            exit(0);
        }
        if (command == "triggers") {
            std::cout << ConfigController::get_all_supported_triggers() << std::endl;
        }
        if (command == "actions") {
            std::cout << ConfigController::get_all_supported_actions() << std::endl;
        }
        if (command == "queries") {
            std::cout << ConfigController::get_all_supported_queries() << std::endl;
        }
    }
}