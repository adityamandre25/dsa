#include <stdio.h>
#include <stdlib.h>
#define MAX 8

int stck[MAX];
int top = -1;

void push(int x) {
    if (top == MAX - 1) {
        printf("Stack Overflow\n");
        return;
    }
    top = top + 1;
    stck[top] = x;
    printf("%d pushed into stack\n", x);
}

void pop() {
    if (top == -1) {
        printf("Stack Underflow\n");
        return;
    }
    printf("%d popped from stack\n", stck[top]);
    top--;
}

void display() {
    int i;
    if (top == -1) {
        printf("Stack Empty\n");
        return;
    }
    for (i = top; i >= 0; i--) {
        printf("%d\n", stck[i]);
    }
}

int main() {
    int ch, data;
    while (1) {
        printf("\n   ... Stack Menu....\n");
        printf("1.Push\n");
        printf("2.Pop\n");
        printf("3.Display\n");
        printf("4.Exit\n");
        printf("Enter the choice: ");
        scanf("%d", &ch);
        switch (ch) {
        case 1:
            printf("Enter element to push:\n");
            scanf("%d", &data);
            push(data);
            break;
        case 2:
            pop();
            break;
        case 3:
            display();
            break;
        default:
            printf("Invalid Choice! please try again\n");
            exit(0);
        }
    }
    return 0;
}
