#include <stdio.h>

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
