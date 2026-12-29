#include <stdio.h>

struct Employee {
    int emp_id;
    char emp_name[30];
    float emp_salary;
};

int main() {
    struct Employee emp[5];
    int n, i, searchId, found;
    printf("Enter number of employees: ");
    scanf("%d", &n);
    for (i = 0; i < n; i++) {
        printf("\nEnter details of Employee %d\n", i + 1);
        printf("Employee ID: ");
        scanf("%d", &emp[i].emp_id);
        printf("Employee Name: ");
        scanf("%s", emp[i].emp_name);
        printf("Salary: ");
        scanf("%f", &emp[i].emp_salary);
    }
    printf("\n===== EMPLOYEE DETAILS =====\n");
    for (i = 0; i < n; i++) {
        printf("\nEmployee %d\n", i + 1);
        printf("EmpID     : %d\n", emp[i].emp_id);
        printf("Name   : %s\n", emp[i].emp_name);
        printf("Salary : %.2f\n", emp[i].emp_salary);
    }
    printf("\nEnter Employee ID to search: ");
    scanf("%d", &searchId);
    found = 0;
    for (i = 0; i < n; i++) {
        if (emp[i].emp_id == searchId) {
            printf("\nEmployee Found!\n");
            printf("EMPID     : %d\n", emp[i].emp_id);
            printf("Name   : %s\n", emp[i].emp_name);
            printf("Salary : %.2f\n", emp[i].emp_name);
            found = 1;
            break;
        }
    }
    if (found == 0) {
        printf("\nEmployee ID %d does not exist.\n", searchId);
    }
    return 0;
}
