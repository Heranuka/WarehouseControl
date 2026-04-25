package items_test

import (
	"context"
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"testing"
	"wb-l3.7/internal/models/domain"
	"wb-l3.7/internal/service/items"
	"wb-l3.7/internal/service/items/mocks"
)

func TestCreateItem(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemStorage := mock_items.NewMockItemStorage(ctrl)
	service := items.NewItemService(mockItemStorage)

	testUserID := uuid.New()
	testItemID := uuid.New()

	testCases := []struct {
		name          string
		userID        uuid.UUID
		item          domain.Item
		mockBehavior  func()
		expectedID    uuid.UUID
		expectedError error
	}{
		{
			name:   "success",
			userID: testUserID,
			item: domain.Item{
				Name:        "Test item",
				Description: "desc",
				Price:       10,
				Stock:       5,
			},
			mockBehavior: func() {
				mockItemStorage.EXPECT().
					Create(gomock.Any(), gomock.Any(), testUserID).
					Return(testItemID, nil)
			},
			expectedID:    testItemID,
			expectedError: nil,
		},
		{
			name:   "storage error",
			userID: testUserID,
			item: domain.Item{
				Name:        "Fail item",
				Description: "desc",
				Price:       5,
				Stock:       3,
			},
			mockBehavior: func() {
				mockItemStorage.EXPECT().
					Create(gomock.Any(), gomock.Any(), testUserID).
					Return(uuid.Nil, fmt.Errorf("db error"))
			},
			expectedID:    uuid.Nil,
			expectedError: fmt.Errorf("item service: create item failed: db error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockBehavior()

			id, err := service.Create(context.Background(), &tc.item, tc.userID)

			assert.Equal(t, tc.expectedID, id)
			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestUpdateItem(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemStorage := mock_items.NewMockItemStorage(ctrl)
	service := items.NewItemService(mockItemStorage)

	testUserID := uuid.New()
	testItemID := uuid.New()

	testCases := []struct {
		name          string
		userID        uuid.UUID
		item          domain.Item
		mockBehavior  func()
		expectedError error
	}{
		{
			name:   "success",
			userID: testUserID,
			item: domain.Item{
				ID:          testItemID,
				Name:        "UpdatedItem",
				Description: "UpdatedDescription",
				Price:       15.0,
				Stock:       7,
			},
			mockBehavior: func() {
				mockItemStorage.EXPECT().
					Update(gomock.Any(), gomock.Any(), testUserID).
					Return(nil).
					Times(1)
			},
			expectedError: nil,
		},
		{
			name:   "storage error",
			userID: testUserID,
			item: domain.Item{
				ID:          testItemID,
				Name:        "FailUpdate",
				Description: "Desc",
				Price:       5.0,
				Stock:       1,
			},
			mockBehavior: func() {
				mockItemStorage.EXPECT().
					Update(gomock.Any(), gomock.Any(), testUserID).
					Return(fmt.Errorf("db error")).
					Times(1)
			},
			expectedError: fmt.Errorf("item service: update item failed: db error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockBehavior()

			err := service.Update(context.Background(), &tc.item, tc.userID)
			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestDeleteItem(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemStorage := mock_items.NewMockItemStorage(ctrl)
	service := items.NewItemService(mockItemStorage)

	testUserID := uuid.New()
	testItemID := uuid.New()

	testCases := []struct {
		name          string
		itemID        uuid.UUID
		userID        uuid.UUID
		mockBehavior  func()
		expectedError error
	}{
		{
			name:   "success",
			itemID: testItemID,
			userID: testUserID,
			mockBehavior: func() {
				mockItemStorage.EXPECT().Delete(gomock.Any(), testItemID, testUserID).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:   "storage error",
			itemID: testItemID,
			userID: testUserID,
			mockBehavior: func() {
				mockItemStorage.EXPECT().Delete(gomock.Any(), testItemID, testUserID).Return(fmt.Errorf("db error"))
			},
			expectedError: fmt.Errorf("item service: delete item failed: db error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.mockBehavior()

			err := service.Delete(context.Background(), tc.itemID, tc.userID)
			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
