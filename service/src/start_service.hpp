#pragma once

#define WIN32_LEAN_AND_MEAN

#include <iostream>
#ifdef _WIN32
    #include <windows.h>
    #define sleep(x) Sleep(x * 1000)
#else
    #include <unistd.h>
#endif
#include "server.hpp"
#include "config_controller.hpp"
#include "logger.hpp"
#include "device_control.hpp"
#include "system_calls.hpp"


void start_service();
