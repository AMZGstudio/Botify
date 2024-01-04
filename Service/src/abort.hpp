#pragma once
#include <iostream>
#include <thread>
#include <chrono>
#include "logger.hpp"

// just a simple function that will abort the program
void abort_program()
{
	Log::message("Aborting program...");
	exit(0);
}

// abort thread that gets a refrence to the abort variable
void abort_thread(bool& abort)
{
	while (true)
	{
		if (abort)
		{
			abort_program();
		}
		// sleep for 1 second
		std::this_thread::sleep_for(std::chrono::seconds(1));
	}
}