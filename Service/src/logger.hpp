#pragma once
#include <iostream>

#define COLOR_RED "31"

class Log
{
private: 
    // logs are level 0
    // errors are level 1
    // it will display 
    static bool level_to_show;

public:
    static void error(const std::string& err, int line);
    static void message(const std::string& msg);
};