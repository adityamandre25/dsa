#include <stdio.h>
#include <stdlib.h>

struct Node {
    int data;
    struct Node *prev;
    struct Node *next;
};

struct Node *head = NULL;

struct Node* createNode(int data) {
    struct Node *newNode;
    newNode = (struct Node*)malloc(sizeof(struct Node));
    newNode->data = data;
    newNode->prev = NULL;
    newNode->next = NULL;
    return newNode;
}

void insertFront(int data) {
    struct Node *newNode;
    newNode = createNode(data);
    if (head == NULL) {
        head = newNode;
    } else {
        newNode->next = head;
        head->prev = newNode;
        head = newNode;
    }
    printf("Node inserted at front.\n");
}

void insertLeft(int data, int key) {
    struct Node *newNode, *temp;
    temp = head;
    while (temp != NULL && temp->data != key) {
        temp = temp->next;
    }
    if (temp == NULL) {
        printf("Key %d not found.\n", key);
        return;
    }
    newNode = createNode(data);
    if (temp == head) {
        newNode->next = head;
        head->prev = newNode;
        head = newNode;
    } else {
        newNode->prev = temp->prev;
        newNode->next = temp;
        temp->prev->next = newNode;
        temp->prev = newNode;
    }
    printf("Node inserted to the left of %d.\n", key);
}

void deleteNode(int data) {
    struct Node *temp;
    temp = head;
    while (temp != NULL && temp->data != data) {
        temp = temp->next;
    }
    if (temp == NULL) {
        printf("Node with data %d not found.\n", data);
        return;
    }
    if (temp == head) {
        head = temp->next;
        if (head != NULL)
            head->prev = NULL;
    } else {
        temp->prev->next = temp->next;
        if (temp->next != NULL)
            temp->next->prev = temp->prev;
    }
    free(temp);
    printf("Node %d deleted successfully.\n", data);
}

void display() {
    struct Node *temp;
    if (head == NULL) {
        printf("List is empty.\n");
        return;
    }
    temp = head;
    printf("Doubly Linked List:\n");
    while (temp != NULL) {
        printf("%d <-> ", temp->data);
        temp = temp->next;
    }
    printf("NULL\n");
}

int main() {
    int choice, data, key, n, i;
    while (1) {
        printf("\n===== DOUBLY LINKED LIST =====\n");
        printf("1. Create List (Insert at Front)\n");
        printf("2. Insert Node to Left of a Key\n");
        printf("3. Delete Node\n");
        printf("4. Display List\n");
        printf("5. Exit\n");
        printf("Enter your choice: ");
        scanf("%d", &choice);
        switch (choice) {
        case 1:
            printf("Enter number of nodes: ");
            scanf("%d", &n);
            for (i = 0; i < n; i++) {
                printf("Enter data: ");
                scanf("%d", &data);
                insertFront(data);
            }
            break;
        case 2:
            printf("Enter data for new node: ");
            scanf("%d", &data);
            printf("Enter key value: ");
            scanf("%d", &key);
            insertLeft(data, key);
            break;
        case 3:
            printf("Enter data to delete: ");
            scanf("%d", &data);
            deleteNode(data);
            break;
        case 4:
            display();
            break;
        case 5:
            printf("Program terminated.\n");
            exit(0);
        default:
            printf("Invalid choice. Try again.\n");
        }
    }
    return 0;
}
