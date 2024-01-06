#include "logger.hpp"

bool Log::level_to_show = 0;

void Log::error(const std::string &err, int line)
{
   std::cerr << "\x1B[" COLOR_RED "mError: (ln"<< line << ") " << err << "\x1B[" "00m" << std::endl; 
}

void Log::message(const std::string &msg)
{
    std::cout << "Log: " << msg << std::endl;
}
