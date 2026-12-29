#include <stdio.h>
#include <stdlib.h>
#define MAX 20

int heap[MAX];
int n = 0;

void insert(int value) {
    int i, parent;
    if (n == MAX) {
        printf("Heap Overflow! Heap is full.\n");
        return;
    }
    i = n;
    heap[n] = value;
    n++;
    while (i > 0) {
        parent = (i - 1) / 2;
        if (heap[parent] < heap[i]) {
            int temp = heap[parent];
            heap[parent] = heap[i];
            heap[i] = temp;
            i = parent;
        } else {
            break;
        }
    }
    printf("Priority %d inserted successfully.\n", value);
}

void display() {
    int i;
    if (n == 0) {
        printf("Heap is empty.\n");
        return;
    }
    printf("\nMax Heap: ");
    for (i = 0; i < n; i++) {
        printf("%d ", heap[i]);
    }
    printf("\n");
}

int main() {
    int choice, priority;
    while (1) {
        printf("\n========== MAX HEAP ==========\n");
        printf("1. Insert Packet Priority\n");
        printf("2. Display Max Heap\n");
        printf("3. Exit\n");
        printf("Enter your choice: ");
        scanf("%d", &choice);
        switch (choice) {
        case 1:
            printf("Enter packet priority: ");
            scanf("%d", &priority);
            insert(priority);
            break;
        case 2:
            display();
            break;
        case 3:
            printf("Program terminated.\n");
            exit(0);
        default:
            printf("Invalid choice! Please try again.\n");
        }
    }
    return 0;
}
