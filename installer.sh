#!/bin/bash

# Configuration
RANGE_CONFIG="ludus/range.yml"
PREP_SCRIPT="./prep_roles.sh"
ROLES_DIR="ludus"

# Function to check dependencies
check_dependencies() {
    echo "--- Checking Dependencies ---"
    local missing=0
    for cmd in npm go ludus; do
        if ! command -v "$cmd" >/dev/null 2>&1; then
            echo "ERROR: $cmd is not installed or not in PATH."
            missing=1
        else
            echo "OK: $cmd found."
        fi
    done

    if [ $missing -ne 0 ]; then
        echo "Please install missing dependencies and try again."
        exit 1
    fi
    echo "-----------------------------"
}

# Function to build roles
build_roles() {
    if [ -f "$PREP_SCRIPT" ]; then
        echo "Running artifact preparation script..."
        bash "$PREP_SCRIPT"
    else
        echo "ERROR: $PREP_SCRIPT not found."
    fi
}

# Function to add roles to Ludus
add_roles() {
    echo "Adding Ansible roles to Ludus..."
    for role_path in "$ROLES_DIR"/gcrp_*; do
        if [ -d "$role_path" ]; then
            role_name=$(basename "$role_path")
            echo "Adding role: $role_name"
            ludus ansible role add -d "$role_path" -f
        fi
    done
}

# Function to remove roles from Ludus
remove_roles() {
    echo "Removing Ansible roles from Ludus..."
    for role_path in "$ROLES_DIR"/gcrp_*; do
        if [ -d "$role_path" ]; then
            role_name=$(basename "$role_path")
            echo "Removing role: $role_name"
            ludus ansible role rm "$role_name" 2>/dev/null || echo "Note: $role_name not found or already removed."
        fi
    done
}

# Function to set range config
set_range_config() {
    if [ -f "$RANGE_CONFIG" ]; then
        echo "Setting Ludus range configuration..."
        ludus range config set -f "$RANGE_CONFIG"
    else
        echo "ERROR: $RANGE_CONFIG not found."
    fi
}

# Function to show help
show_help() {
    echo "--- Instructions ---"
    echo "To deploy the range after preparing everything:"
    echo "1. Run: ludus range deploy"
    echo "2. Monitor progress in the Ludus web UI or via: ludus range status"
    echo "3. If you only want to deploy specific roles: ludus range deploy --only-roles"
    echo "--------------------"
}

# Main Menu
check_dependencies

while true; do
    echo ""
    echo "=== GCRP Ludus Range Installer ==="
    echo "1. Build role artifacts (prep_roles.sh)"
    echo "2. Add Ansible roles to Ludus"
    echo "3. Remove Ansible roles from Ludus (Cleanup)"
    echo "4. Set range configuration"
    echo "5. Show deployment instructions"
    echo "6. Exit"
    read -p "Select an option (1-6): " CHOICE

    case $CHOICE in
        1)
            build_roles
            ;;
        2)
            add_roles
            ;;
        3)
            remove_roles
            ;;
        4)
            set_range_config
            ;;
        5)
            show_help
            ;;
        6)
            echo "Exiting."
            exit 0
            ;;
        *)
            echo "Invalid option. Please try again."
            ;;
    esac
done
