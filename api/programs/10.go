#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#define MAX 5

struct Customer {
    char name[30];
    int token;
    int serviceTime;
};

struct Customer queue[MAX];
int front = -1;
int rear = -1;

void enqueue() {
    struct Customer c;
    if (rear == MAX - 1) {
        printf("\nQueue Overflow! Queue is full.\n");
        return;
    }
    printf("\nEnter Customer Name: ");
    scanf(" %[^\n]", c.name);
    printf("Enter Token Number: ");
    scanf("%d", &c.token);
    printf("Enter Service Time (minutes): ");
    scanf("%d", &c.serviceTime);
    if (front == -1)
        front = 0;
    rear++;
    queue[rear] = c;
    printf("Customer added successfully.\n");
}

void dequeue() {
    struct Customer c;
    if (front == -1 || front > rear) {
        printf("\nQueue Underflow! No customers waiting.\n");
        return;
    }
    c = queue[front];
    printf("\nCustomer Being Served:\n");
    printf("Name         : %s\n", c.name);
    printf("Token Number : %d\n", c.token);
    printf("Service Time : %d minutes\n", c.serviceTime);
    front++;
    if (front > rear) {
        front = -1;
        rear = -1;
    }
}

void display() {
    int i;
    if (front == -1) {
        printf("\nQueue is empty.\n");
        return;
    }
    printf("\nCustomers Waiting in Queue:\n");
    printf("--------------------------------------\n");
    for (i = front; i <= rear; i++) {
        printf("Name         : %s\n", queue[i].name);
        printf("Token Number : %d\n", queue[i].token);
        printf("Service Time : %d minutes\n", queue[i].serviceTime);
        printf("--------------------------------------\n");
    }
}

void peek() {
    if (front == -1) {
        printf("\nQueue is empty. No customer waiting.\n");
        return;
    }
    printf("\nFirst Customer to be Served:\n");
    printf("Name         : %s\n", queue[front].name);
    printf("Token Number : %d\n", queue[front].token);
}

int main() {
    int choice;
    while (1) {
        printf("\n========== CUSTOMER SERVICE QUEUE ==========\n");
        printf("1. Add Customer\n");
        printf("2. Serve Customer\n");
        printf("3. Display All Customers\n");
        printf("4. Display First Customer\n");
        printf("5. Exit\n");
        printf("Enter your choice: ");
        scanf("%d", &choice);
        switch (choice) {
        case 1:
            enqueue();
            break;
        case 2:
            dequeue();
            break;
        case 3:
            display();
            break;
        case 4:
            peek();
            break;
        case 5:
            printf("\nProgram terminated.\n");
            exit(0);
        default:
            printf("\nInvalid choice! Please try again.\n");
        }
    }
    return 0;
}
