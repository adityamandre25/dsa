#include <stdio.h>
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
