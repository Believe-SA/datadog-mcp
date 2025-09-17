# V2EventResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**V2Event**](V2Event.md) |  | [optional] 

## Methods

### NewV2EventResponse

`func NewV2EventResponse() *V2EventResponse`

NewV2EventResponse instantiates a new V2EventResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewV2EventResponseWithDefaults

`func NewV2EventResponseWithDefaults() *V2EventResponse`

NewV2EventResponseWithDefaults instantiates a new V2EventResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *V2EventResponse) GetData() V2Event`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *V2EventResponse) GetDataOk() (*V2Event, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *V2EventResponse) SetData(v V2Event)`

SetData sets Data field to given value.

### HasData

`func (o *V2EventResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


