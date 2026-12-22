
#include "commands.hpp"

#include <chrono>
#include <ctime>
#include <filesystem>
#include <fstream>
#include <iomanip>
#include <iostream>
#include <sstream>
#include <stdexcept>
#include <string>

namespace fs = std::filesystem;

namespace cfj
{

    std::string get_timestamp()
    {
        const auto now = std::chrono::system_clock::now();
        const std::time_t current_time =
            std::chrono::system_clock::to_time_t(now);

        std::tm local_time{};

        if (localtime_r(&current_time, &local_time) == nullptr)
        {
            throw std::runtime_error("Failed to get local time.");
        }

        char date[32];
        char timezone[8];

        std::strftime(date, sizeof(date),
                      "%Y-%m-%d %H:%M:%S", &local_time);

        std::strftime(timezone, sizeof(timezone),
                      "%z", &local_time);

        std::string tz = timezone;

        // Convert +0200 into +02:00.
        if (tz.size() == 5)
        {
            tz.insert(3, ":");
        }

        return std::string(date) + " " + tz;
    }

    std::string get_date()
    {
        const auto now = std::chrono::system_clock::now();
        const std::time_t current_time =
            std::chrono::system_clock::to_time_t(now);

        std::tm local_time{};

        if (localtime_r(&current_time, &local_time) == nullptr)
        {
            throw std::runtime_error("Failed to get local date.");
        }

        std::ostringstream result;
        result << std::put_time(&local_time, "%Y-%m-%d");

        return result.str();
    }

    std::string read_file(const fs::path &path)
    {
        std::ifstream file(path, std::ios::binary);

        if (!file)
        {
            throw std::runtime_error("Cannot open " + path.string());
        }

        std::ostringstream content;
        content << file.rdbuf();

        if (file.bad())
        {
            throw std::runtime_error("Failed to read " + path.string());
        }

        return content.str();
    }

    void create_template(bool classic)
    {
        const fs::path path = "main.cpp";

        std::ofstream file(path, std::ios::binary | std::ios::trunc);

        if (!file)
        {
            throw std::runtime_error("Cannot create main.cpp");
        }

        file << "// Generated at: " << get_timestamp() << "\n";
        file << "// I'm so normal.\n\n";

        file << "#include <bits/stdc++.h>\n";
        file << "using namespace std;\n\n";

        file << "void testCase()\n";
        file << "{\n\n";
        file << "    //\n";
        file << "}\n\n";

        file << "int main()\n";
        file << "{\n";
        file << "    ios::sync_with_stdio(false);\n";
        file << "    cin.tie(nullptr);\n\n";

        if (classic)
        {
            file << "    testCase();\n\n";

            file << "    if (getenv(\"LOCAL\") && *getenv(\"LOCAL\"))\n";
            file << "    {\n";
            file << "        cout << \"-----------------------------\\n\";\n";
            file << "    }\n";
        }
        else
        {
            file << "    int tc;\n";
            file << "    cin >> tc;\n\n";

            file << "    while (tc--)\n";
            file << "    {\n";
            file << "        testCase();\n\n";

            file << "        if (getenv(\"LOCAL\") && *getenv(\"LOCAL\"))\n";
            file << "        {\n";
            file << "            cout << \"-----------------------------\\n\";\n";
            file << "        }\n";

            file << "    }\n";
        }

        file << "\n    return 0;\n";
        file << "}\n";

        if (!file)
        {
            throw std::runtime_error("Failed to write main.cpp");
        }

        std::cout << "Generated main.cpp successfully.\n";
    }

    void save_solution()
    {
        const fs::path source = "main.cpp";

        if (!fs::exists(source) || !fs::is_regular_file(source))
        {
            throw std::runtime_error("main.cpp does not exist.");
        }

        // Read the original solution.
        const std::string content = read_file(source);

        const std::string timestamp = get_timestamp();
        const std::string date = get_date();

        // Create today's session directory.
        const fs::path session_dir = fs::path("sessions") / date;

        fs::create_directories(session_dir);

        // Find the next available problem filename.
        std::size_t index = 1;
        fs::path destination;

        do
        {
            destination = session_dir /
                          ("problem_" + std::to_string(index) + ".cpp");

            index++;

        } while (fs::exists(destination));

        // Generate metadata.
        std::ostringstream metadata;

        metadata << "/*\n"
                 << " * Problem link:\n"
                 << " * Problem name:\n"
                 << " * Saved at: " << timestamp << "\n"
                 << " * Notes:\n"
                 << " * Thinking time:\n"
                 << " * Implementation time:\n"
                 << " */\n\n";

        // Save metadata + original solution.
        std::ofstream file(destination, std::ios::binary);

        if (!file)
        {
            throw std::runtime_error(
                "Cannot create " + destination.string());
        }

        file << metadata.str() << content;

        if (!file)
        {
            throw std::runtime_error(
                "Failed to write " + destination.string());
        }

        std::cout << "Saved solution: "
                  << destination << '\n';
    }

}
