#include <stdio.h>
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
