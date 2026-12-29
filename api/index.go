package handler

import (
	"io"
	"net/http"
	"strings"
)

const cacheControlHeader = "public, max-age=86400, s-maxage=31536000, stale-while-revalidate=86400"

var programs = map[string]string{
	"1": `#include <stdio.h>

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
            printf("Salary : %.2f\n", emp[i].emp_salary);
            found = 1;
            break;
        }
    }
    if (found == 0) {
        printf("\nEmployee ID %d does not exist.\n", searchId);
    }
    return 0;
}
`,
	"2": `#include <stdio.h>
#define MAX 100

int binarySearch(int a[], int n, int key) {
    int low = 0;
    int high = n - 1;
    int mid;
    while (low <= high) {
        mid = (low + high) / 2;
        if (a[mid] == key)
            return mid;
        else if (key < a[mid])
            high = mid - 1;
        else
            low = mid + 1;
    }
    return -1;
}

int recursiveBinarySearch(int a[], int low, int high, int key) {
    int mid;
    if (low > high)
        return -1;
    mid = (low + high) / 2;
    if (a[mid] == key)
        return mid;
    else if (key < a[mid])
        return recursiveBinarySearch(a, low, mid - 1, key);
    else
        return recursiveBinarySearch(a, mid + 1, high, key);
}

int main() {
    int a[MAX], n, key;
    int choice, result;
    int i;
    printf("Enter the number of elements: ");
    scanf("%d", &n);
    printf("Enter %d integers in sorted order:\n", n);
    for (i = 0; i < n; i++) {
        scanf("%d", &a[i]);
    }
    do {
        printf("\n===== BINARY SEARCH MENU =====\n");
        printf("1. Binary Search\n");
        printf("2. Recursive Binary Search\n");
        printf("3. Exit\n");
        printf("Enter your choice: ");
        scanf("%d", &choice);
        switch (choice) {
        case 1:
            printf("Enter the key to search: ");
            scanf("%d", &key);
            result = binarySearch(a, n, key);
            if (result == -1)
                printf("Key %d not found.\n", key);
            else
                printf("Key %d found at position %d.\n", key, result + 1);
            break;
        case 2:
            printf("Enter the key to search: ");
            scanf("%d", &key);
            result = recursiveBinarySearch(a, 0, n - 1, key);
            if (result == -1)
                printf("Key %d not found.\n", key);
            else
                printf("Key %d found at position %d.\n", key, result + 1);
            break;
        case 3:
            printf("Exiting program...\n");
            break;
        default:
            printf("Invalid choice! Please try again.\n");
        }
    } while (choice != 3);
    return 0;
}
`,
	"3": `#include <stdio.h>

int main() {
    int a[10][10], tuple[50][3];
    int m, n, i, j, k = 1;
    int search, found = 0;
    printf("Enter number of rows and columns: ");
    scanf("%d %d", &m, &n);
    printf("Enter the matrix elements:\n");
    for (i = 0; i < m; i++) {
        for (j = 0; j < n; j++) {
            scanf("%d", &a[i][j]);
            if (a[i][j] != 0) {
                tuple[k][0] = i;
                tuple[k][1] = j;
                tuple[k][2] = a[i][j];
                k++;
            }
        }
    }
    tuple[0][0] = m;
    tuple[0][1] = n;
    tuple[0][2] = k - 1;
    printf("\nThree-Tuple Representation:\n");
    printf("Row\tColumn\tValue\n");
    for (i = 0; i < k; i++) {
        printf("%d\t%d\t%d\n", tuple[i][0], tuple[i][1], tuple[i][2]);
    }
    printf("\nEnter the element to search: ");
    scanf("%d", &search);
    for (i = 1; i < k; i++) {
        if (tuple[i][2] == search) {
            printf("\nElement %d found at position (%d, %d)\n", search, tuple[i][0], tuple[i][1]);
            found = 1;
        }
    }
    if (found == 0) {
        printf("\nElement %d is not present in the sparse matrix.\n", search);
    }
    return 0;
}
`,
	"4": `#include <stdio.h>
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
`,
	"5": `#include <stdio.h>
#include <string.h>
#include <ctype.h>
#define MAX 100

char stack[MAX];
int top = -1;

void push(char ch) {
    stack[++top] = ch;
}

char pop() {
    return stack[top--];
}

int precedence(char ch) {
    if (ch == '$')
        return 3;
    if (ch == '*' || ch == '/')
        return 2;
    if (ch == '+' || ch == '-')
        return 1;
    return 0;
}

int main() {
    char infix[MAX], postfix[MAX];
    int i, j = 0;
    char ch;
    printf("Enter a valid infix expression: ");
    scanf("%s", infix);
    for (i = 0; infix[i] != '\0'; i++) {
        ch = infix[i];
        if (isalnum(ch)) {
            postfix[j++] = ch;
        } else if (ch == '(') {
            push(ch);
        } else if (ch == ')') {
            while (top != -1 && stack[top] != '(') {
                postfix[j++] = pop();
            }
            pop();
        } else {
            while (top != -1 && stack[top] != '(' && precedence(stack[top]) >= precedence(ch)) {
                postfix[j++] = pop();
            }
            push(ch);
        }
    }
    while (top != -1) {
        postfix[j++] = pop();
    }
    postfix[j] = '\0';
    printf("\nInfix Expression   : %s", infix);
    printf("\nPostfix Expression : %s\n", postfix);
    return 0;
}
`,
	"6": `#include <stdio.h>
#include <ctype.h>
#define MAX 100

int stack[MAX];
int top = -1;

void push(int value) {
    stack[++top] = value;
}

int pop() {
    return stack[top--];
}

int main() {
    char postfix[MAX];
    int i, a, b, result;
    printf("Enter a valid postfix expression: ");
    scanf("%s", postfix);
    for (i = 0; postfix[i] != '\0'; i++) {
        if (isdigit(postfix[i])) {
            push(postfix[i] - '0');
        } else {
            b = pop();
            a = pop();
            switch (postfix[i]) {
            case '+':
                result = a + b;
                break;
            case '-':
                result = a - b;
                break;
            case '*':
                result = a * b;
                break;
            case '/':
                result = a / b;
                break;
            }
            push(result);
        }
    }
    result = pop();
    printf("Result = %d\n", result);
    return 0;
}
`,
	"7": `#include <stdio.h>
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
`,
	"8": `#include <stdio.h>
#include <stdlib.h>

struct Node {
    int data;
    struct Node *left;
    struct Node *right;
};

struct Node *root = NULL;

struct Node* createNode(int data) {
    struct Node *newNode;
    newNode = (struct Node*)malloc(sizeof(struct Node));
    newNode->data = data;
    newNode->left = NULL;
    newNode->right = NULL;
    return newNode;
}

struct Node* insert(struct Node *root, int data) {
    if (root == NULL) {
        return createNode(data);
    }
    if (data < root->data) {
        root->left = insert(root->left, data);
    } else if (data > root->data) {
        root->right = insert(root->right, data);
    } else {
        printf("Duplicate value %d not inserted.\n", data);
    }
    return root;
}

void inorder(struct Node *root) {
    if (root != NULL) {
        inorder(root->left);
        printf("%d ", root->data);
        inorder(root->right);
    }
}

void preorder(struct Node *root) {
    if (root != NULL) {
        printf("%d ", root->data);
        preorder(root->left);
        preorder(root->right);
    }
}

void postorder(struct Node *root) {
    if (root != NULL) {
        postorder(root->left);
        postorder(root->right);
        printf("%d ", root->data);
    }
}

int main() {
    int choice, n, data, i;
    while (1) {
        printf("\n===== BINARY SEARCH TREE =====\n");
        printf("1. Create BST\n");
        printf("2. Inorder Traversal\n");
        printf("3. Preorder Traversal\n");
        printf("4. Postorder Traversal\n");
        printf("5. Exit\n");
        printf("Enter your choice: ");
        scanf("%d", &choice);
        switch (choice) {
        case 1:
            printf("Enter number of elements: ");
            scanf("%d", &n);
            root = NULL;
            printf("Enter %d integer elements:\n", n);
            for (i = 0; i < n; i++) {
                scanf("%d", &data);
                root = insert(root, data);
            }
            printf("Binary Search Tree created successfully.\n");
            break;
        case 2:
            if (root == NULL) {
                printf("BST is empty.\n");
            } else {
                printf("Inorder Traversal: ");
                inorder(root);
                printf("\n");
            }
            break;
        case 3:
            if (root == NULL) {
                printf("BST is empty.\n");
            } else {
                printf("Preorder Traversal: ");
                preorder(root);
                printf("\n");
            }
            break;
        case 4:
            if (root == NULL) {
                printf("BST is empty.\n");
            } else {
                printf("Postorder Traversal: ");
                postorder(root);
                printf("\n");
            }
            break;
        case 5:
            printf("Program terminated.\n");
            exit(0);
        default:
            printf("Invalid choice. Please try again.\n");
        }
    }
    return 0;
}
`,
	"9": `#include <stdio.h>
#include <ctype.h>
#define MAX 100

char stack[MAX];
int top = -1;

void push(char ch) {
    stack[++top] = ch;
}

char pop() {
    return stack[top--];
}

int precedence(char ch) {
    if (ch == '*' || ch == '/')
        return 2;
    if (ch == '+' || ch == '-')
        return 1;
    return 0;
}

int main() {
    char infix[MAX], postfix[MAX];
    int i, j = 0;
    char ch;
    printf("Enter a valid infix expression: ");
    scanf("%99s", infix);
    for (i = 0; infix[i] != '\0'; i++) {
        ch = infix[i];
        if (isalnum((unsigned char)ch)) {
            postfix[j++] = ch;
        } else if (ch == '(') {
            push(ch);
        } else if (ch == ')') {
            while (top != -1 && stack[top] != '(') {
                postfix[j++] = pop();
            }
            if (top != -1)
                pop();
        } else {
            while (top != -1 && stack[top] != '(' && precedence(stack[top]) >= precedence(ch)) {
                postfix[j++] = pop();
            }
            push(ch);
        }
    }
    while (top != -1) {
        postfix[j++] = pop();
    }
    postfix[j] = '\0';
    printf("\nInfix Expression   : %s", infix);
    printf("\nPostfix Expression : %s\n", postfix);
    return 0;
}
`,
	"10": `#include <stdio.h>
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
`,
	"11": `#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct Song {
    char title[50];
    char artist[50];
    int duration;
    struct Song *next;
};

struct Song *head = NULL;

struct Song* createSong() {
    struct Song *newSong;
    newSong = (struct Song*)malloc(sizeof(struct Song));
    printf("Enter Song Title: ");
    scanf(" %[^\n]", newSong->title);
    printf("Enter Artist Name: ");
    scanf(" %[^\n]", newSong->artist);
    printf("Enter Duration (in seconds): ");
    scanf("%d", &newSong->duration);
    newSong->next = NULL;
    return newSong;
}

void displayFirst() {
    if (head != NULL) {
        printf("Currently First Song: %s\n", head->title);
    }
}

void insertBeginning() {
    struct Song *newSong;
    newSong = createSong();
    newSong->next = head;
    head = newSong;
    printf("Song added at beginning successfully.\n");
    displayFirst();
}

void insertEnd() {
    struct Song *newSong;
    struct Song *temp;
    newSong = createSong();
    if (head == NULL) {
        head = newSong;
    } else {
        temp = head;
        while (temp->next != NULL) {
            temp = temp->next;
        }
        temp->next = newSong;
    }
    printf("Song added at end successfully.\n");
    displayFirst();
}

void deleteFirst() {
    struct Song *temp;
    if (head == NULL) {
        printf("Playlist is empty. Cannot delete.\n");
        return;
    }
    temp = head;
    head = head->next;
    printf("Removed Song: %s\n", temp->title);
    free(temp);
    displayFirst();
}

void deleteLast() {
    struct Song *temp;
    struct Song *prev;
    if (head == NULL) {
        printf("Playlist is empty. Cannot delete.\n");
        return;
    }
    if (head->next == NULL) {
        printf("Removed Song: %s\n", head->title);
        free(head);
        head = NULL;
        printf("Playlist is now empty.\n");
        return;
    }
    temp = head;
    while (temp->next != NULL) {
        prev = temp;
        temp = temp->next;
    }
    prev->next = NULL;
    printf("Removed Song: %s\n", temp->title);
    free(temp);
    displayFirst();
}

void displayPlaylist() {
    struct Song *temp;
    if (head == NULL) {
        printf("Playlist is empty.\n");
        return;
    }
    temp = head;
    printf("\n========== PLAYLIST ==========\n");
    while (temp != NULL) {
        printf("Song Title : %s\n", temp->title);
        printf("Artist     : %s\n", temp->artist);
        printf("Duration   : %d seconds\n", temp->duration);
        printf("------------------------------\n");
        temp = temp->next;
    }
}

int main() {
    int choice;
    while (1) {
        printf("\n========== MUSIC PLAYLIST ==========\n");
        printf("1. Add Song at Beginning\n");
        printf("2. Add Song at End\n");
        printf("3. Remove First Song\n");
        printf("4. Remove Last Song\n");
        printf("5. Display Playlist\n");
        printf("6. Exit\n");
        printf("Enter your choice: ");
        scanf("%d", &choice);
        switch (choice) {
        case 1:
            insertBeginning();
            break;
        case 2:
            insertEnd();
            break;
        case 3:
            deleteFirst();
            break;
        case 4:
            deleteLast();
            break;
        case 5:
            displayPlaylist();
            break;
        case 6:
            printf("Program terminated.\n");
            exit(0);
        default:
            printf("Invalid choice! Please try again.\n");
        }
    }
    return 0;
}
`,
	"12": `#include <stdio.h>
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
`,
	"13": `#include <stdio.h>
#include <stdlib.h>

enum Color {
    RED,
    BLACK
};

struct Node {
    int data;
    int color;
    struct Node *left;
    struct Node *right;
    struct Node *parent;
};

struct Node *root = NULL;

struct Node* createNode(int data) {
    struct Node *newNode;
    newNode = (struct Node*)malloc(sizeof(struct Node));
    newNode->data = data;
    newNode->color = RED;
    newNode->left = NULL;
    newNode->right = NULL;
    newNode->parent = NULL;
    return newNode;
}

void leftRotate(struct Node *x) {
    struct Node *y;
    y = x->right;
    x->right = y->left;
    if (y->left != NULL)
        y->left->parent = x;
    y->parent = x->parent;
    if (x->parent == NULL)
        root = y;
    else if (x == x->parent->left)
        x->parent->left = y;
    else
        x->parent->right = y;
    y->left = x;
    x->parent = y;
    printf("Left Rotation performed at node %d\n", x->data);
}

void rightRotate(struct Node *y) {
    struct Node *x;
    x = y->left;
    y->left = x->right;
    if (x->right != NULL)
        x->right->parent = y;
    x->parent = y->parent;
    if (y->parent == NULL)
        root = x;
    else if (y == y->parent->left)
        y->parent->left = x;
    else
        y->parent->right = x;
    x->right = y;
    y->parent = x;
    printf("Right Rotation performed at node %d\n", y->data);
}

void fixInsertion(struct Node *z) {
    struct Node *y;
    while (z != root && z->parent->color == RED) {
        if (z->parent == z->parent->parent->left) {
            y = z->parent->parent->right;
            if (y != NULL && y->color == RED) {
                printf("Recoloring performed\n");
                z->parent->color = BLACK;
                y->color = BLACK;
                z->parent->parent->color = RED;
                z = z->parent->parent;
            } else {
                if (z == z->parent->right) {
                    z = z->parent;
                    leftRotate(z);
                }
                z->parent->color = BLACK;
                z->parent->parent->color = RED;
                rightRotate(z->parent->parent);
            }
        } else {
            y = z->parent->parent->left;
            if (y != NULL && y->color == RED) {
                printf("Recoloring performed\n");
                z->parent->color = BLACK;
                y->color = BLACK;
                z->parent->parent->color = RED;
                z = z->parent->parent;
            } else {
                if (z == z->parent->left) {
                    z = z->parent;
                    rightRotate(z);
                }
                z->parent->color = BLACK;
                z->parent->parent->color = RED;
                leftRotate(z->parent->parent);
            }
        }
    }
    root->color = BLACK;
}

void insert(int data) {
    struct Node *newNode;
    struct Node *current;
    struct Node *parent;
    newNode = createNode(data);
    if (root == NULL) {
        root = newNode;
        root->color = BLACK;
        printf("Inserted %d as BLACK root.\n", data);
        return;
    }
    current = root;
    parent = NULL;
    while (current != NULL) {
        parent = current;
        if (data < current->data)
            current = current->left;
        else if (data > current->data)
            current = current->right;
        else {
            printf("Duplicate key %d not inserted.\n", data);
            free(newNode);
            return;
        }
    }
    newNode->parent = parent;
    if (data < parent->data)
        parent->left = newNode;
    else
        parent->right = newNode;
    printf("Inserted %d as RED node.\n", data);
    fixInsertion(newNode);
}

void search(int key) {
    struct Node *current = root;
    while (current != NULL) {
        if (key == current->data) {
            printf("Key %d found in the Red-Black Tree.\n", key);
            return;
        } else if (key < current->data)
            current = current->left;
        else
            current = current->right;
    }
    printf("Key %d not found in the Red-Black Tree.\n", key);
}

void inorder(struct Node *root) {
    if (root != NULL) {
        inorder(root->left);
        if (root->color == RED)
            printf("%d(R) ", root->data);
        else
            printf("%d(B) ", root->data);
        inorder(root->right);
    }
}

int main() {
    int choice;
    int key;
    while (1) {
        printf("\n========== RED-BLACK TREE ==========\n");
        printf("1. Insert Key\n");
        printf("2. Search Key\n");
        printf("3. Inorder Traversal\n");
        printf("4. Exit\n");
        printf("Enter your choice: ");
        scanf("%d", &choice);
        switch (choice) {
        case 1:
            printf("Enter key to insert: ");
            scanf("%d", &key);
            insert(key);
            break;
        case 2:
            printf("Enter key to search: ");
            scanf("%d", &key);
            search(key);
            break;
        case 3:
            if (root == NULL)
                printf("Tree is empty.\n");
            else {
                printf("Inorder Traversal:\n");
                printf("(R = Red, B = Black)\n");
                inorder(root);
                printf("\n");
            }
            break;
        case 4:
            printf("Program terminated.\n");
            exit(0);
        default:
            printf("Invalid choice! Please try again.\n");
        }
    }
    return 0;
}
`,
	"14": `#include <stdio.h>
#include <stdlib.h>

struct Node {
    int id;
    int height;
    struct Node *left;
    struct Node *right;
};

int height(struct Node *node) {
    if (node == NULL)
        return 0;
    return node->height;
}

int max(int a, int b) {
    return (a > b) ? a : b;
}

struct Node* createNode(int id) {
    struct Node *newNode;
    newNode = (struct Node*)malloc(sizeof(struct Node));
    newNode->id = id;
    newNode->height = 1;
    newNode->left = NULL;
    newNode->right = NULL;
    return newNode;
}

int getBalance(struct Node *node) {
    if (node == NULL)
        return 0;
    return height(node->left) - height(node->right);
}

struct Node* rightRotate(struct Node *y) {
    struct Node *x;
    struct Node *temp;
    x = y->left;
    temp = x->right;
    x->right = y;
    y->left = temp;
    y->height = 1 + max(height(y->left), height(y->right));
    x->height = 1 + max(height(x->left), height(x->right));
    return x;
}

struct Node* leftRotate(struct Node *x) {
    struct Node *y;
    struct Node *temp;
    y = x->right;
    temp = y->left;
    y->left = x;
    x->right = temp;
    x->height = 1 + max(height(x->left), height(x->right));
    y->height = 1 + max(height(y->left), height(y->right));
    return y;
}

struct Node* insert(struct Node *root, int id) {
    int balance;
    if (root == NULL)
        return createNode(id);
    if (id < root->id)
        root->left = insert(root->left, id);
    else if (id > root->id)
        root->right = insert(root->right, id);
    else {
        printf("Student ID %d already exists.\n", id);
        return root;
    }
    root->height = 1 + max(height(root->left), height(root->right));
    balance = getBalance(root);
    if (balance > 1 && id < root->left->id)
        return rightRotate(root);
    if (balance < -1 && id > root->right->id)
        return leftRotate(root);
    if (balance > 1 && id > root->left->id) {
        root->left = leftRotate(root->left);
        return rightRotate(root);
    }
    if (balance < -1 && id < root->right->id) {
        root->right = rightRotate(root->right);
        return leftRotate(root);
    }
    return root;
}

struct Node* minValueNode(struct Node *node) {
    struct Node *current = node;
    while (current->left != NULL)
        current = current->left;
    return current;
}

struct Node* deleteNode(struct Node *root, int id) {
    int balance;
    struct Node *temp;
    if (root == NULL)
        return root;
    if (id < root->id)
        root->left = deleteNode(root->left, id);
    else if (id > root->id)
        root->right = deleteNode(root->right, id);
    else {
        if (root->left == NULL || root->right == NULL) {
            if (root->left != NULL)
                temp = root->left;
            else
                temp = root->right;
            if (temp == NULL) {
                temp = root;
                root = NULL;
            } else {
                *root = *temp;
            }
            free(temp);
        } else {
            temp = minValueNode(root->right);
            root->id = temp->id;
            root->right = deleteNode(root->right, temp->id);
        }
    }
    if (root == NULL)
        return root;
    root->height = 1 + max(height(root->left), height(root->right));
    balance = getBalance(root);
    if (balance > 1 && getBalance(root->left) >= 0)
        return rightRotate(root);
    if (balance > 1 && getBalance(root->left) < 0) {
        root->left = leftRotate(root->left);
        return rightRotate(root);
    }
    if (balance < -1 && getBalance(root->right) <= 0)
        return leftRotate(root);
    if (balance < -1 && getBalance(root->right) > 0) {
        root->right = rightRotate(root->right);
        return leftRotate(root);
    }
    return root;
}

void search(struct Node *root, int id) {
    if (root == NULL) {
        printf("Student ID %d not found.\n", id);
        return;
    }
    if (id == root->id) {
        printf("Student ID %d found.\n", id);
        return;
    }
    if (id < root->id)
        search(root->left, id);
    else
        search(root->right, id);
}

void inorder(struct Node *root) {
    if (root != NULL) {
        inorder(root->left);
        printf("%d ", root->id);
        inorder(root->right);
    }
}

int main() {
    struct Node *root = NULL;
    int choice, id;
    while (1) {
        printf("\n========== AVL STUDENT RECORD ==========\n");
        printf("1. Insert Student ID\n");
        printf("2. Delete Student ID\n");
        printf("3. Search Student ID\n");
        printf("4. Display Student IDs\n");
        printf("5. Exit\n");
        printf("Enter your choice: ");
        scanf("%d", &choice);
        switch (choice) {
        case 1:
            printf("Enter Student ID: ");
            scanf("%d", &id);
            root = insert(root, id);
            printf("Student ID inserted successfully.\n");
            break;
        case 2:
            printf("Enter Student ID to delete: ");
            scanf("%d", &id);
            if (root == NULL) {
                printf("AVL Tree is empty.\n");
            } else {
                root = deleteNode(root, id);
                printf("Deletion operation completed.\n");
            }
            break;
        case 3:
            printf("Enter Student ID to search: ");
            scanf("%d", &id);
            search(root, id);
            break;
        case 4:
            if (root == NULL) {
                printf("AVL Tree is empty.\n");
            } else {
                printf("Student IDs in sorted order:\n");
                inorder(root);
                printf("\n");
            }
            break;
        case 5:
            printf("Program terminated.\n");
            exit(0);
        default:
            printf("Invalid choice! Please try again.\n");
        }
    }
    return 0;
}
`,
}

// Handler serves C programs from the in-memory map at /1 through /14.
func Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/")
	code, ok := programs[id]
	if !ok {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", cacheControlHeader)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, code)
}
