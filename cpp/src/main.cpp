#include <iostream>
#include <string>

#include "commands.hpp"

int main(int argc, char *argv[])
{

    if (argc != 2)
    {
        std::cerr << "Usage: cfj <new|newc|save>\n";
        return 1;
    }

    const std::string command = argv[1];

    try
    {

        if (command == "new")
        {
            cfj::create_template(false);
        }
        else if (command == "newc")
        {
            cfj::create_template(true);
        }
        else if (command == "save")
        {
            cfj::save_solution();
        }
        else
        {
            std::cerr << "Unknown command: " << command << '\n';
            return 1;
        }
    }
    catch (const std::exception &e)
    {
        std::cerr << "Error: " << e.what() << '\n';
        return 1;
    }

    return 0;
}