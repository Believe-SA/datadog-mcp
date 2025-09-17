# EventsResponseMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Elapsed** | Pointer to **int64** | The time elapsed in milliseconds. | [optional] 
**Page** | Pointer to [**EventsResponseMetadataPage**](EventsResponseMetadataPage.md) |  | [optional] 
**RequestId** | Pointer to **string** | The identifier of the request. | [optional] 
**Status** | Pointer to **string** | The request status. | [optional] 
**Warnings** | Pointer to [**[]EventsWarning**](EventsWarning.md) | A list of warnings (non-fatal errors) encountered. Partial results might be returned if warnings are present in the response. | [optional] 

## Methods

### NewEventsResponseMetadata

`func NewEventsResponseMetadata() *EventsResponseMetadata`

NewEventsResponseMetadata instantiates a new EventsResponseMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsResponseMetadataWithDefaults

`func NewEventsResponseMetadataWithDefaults() *EventsResponseMetadata`

NewEventsResponseMetadataWithDefaults instantiates a new EventsResponseMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetElapsed

`func (o *EventsResponseMetadata) GetElapsed() int64`

GetElapsed returns the Elapsed field if non-nil, zero value otherwise.

### GetElapsedOk

`func (o *EventsResponseMetadata) GetElapsedOk() (*int64, bool)`

GetElapsedOk returns a tuple with the Elapsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElapsed

`func (o *EventsResponseMetadata) SetElapsed(v int64)`

SetElapsed sets Elapsed field to given value.

### HasElapsed

`func (o *EventsResponseMetadata) HasElapsed() bool`

HasElapsed returns a boolean if a field has been set.

### GetPage

`func (o *EventsResponseMetadata) GetPage() EventsResponseMetadataPage`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *EventsResponseMetadata) GetPageOk() (*EventsResponseMetadataPage, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *EventsResponseMetadata) SetPage(v EventsResponseMetadataPage)`

SetPage sets Page field to given value.

### HasPage

`func (o *EventsResponseMetadata) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetRequestId

`func (o *EventsResponseMetadata) GetRequestId() string`

GetRequestId returns the RequestId field if non-nil, zero value otherwise.

### GetRequestIdOk

`func (o *EventsResponseMetadata) GetRequestIdOk() (*string, bool)`

GetRequestIdOk returns a tuple with the RequestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestId

`func (o *EventsResponseMetadata) SetRequestId(v string)`

SetRequestId sets RequestId field to given value.

### HasRequestId

`func (o *EventsResponseMetadata) HasRequestId() bool`

HasRequestId returns a boolean if a field has been set.

### GetStatus

`func (o *EventsResponseMetadata) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EventsResponseMetadata) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EventsResponseMetadata) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *EventsResponseMetadata) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetWarnings

`func (o *EventsResponseMetadata) GetWarnings() []EventsWarning`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *EventsResponseMetadata) GetWarningsOk() (*[]EventsWarning, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *EventsResponseMetadata) SetWarnings(v []EventsWarning)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *EventsResponseMetadata) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


