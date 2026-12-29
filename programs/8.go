#include <stdio.h>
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
