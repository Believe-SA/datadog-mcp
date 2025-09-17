# UserTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Specifies the unique identifier of the user resource. | 
**Type** | [**UserTargetType**](UserTargetType.md) |  | [default to USERS]

## Methods

### NewUserTarget

`func NewUserTarget(id string, type_ UserTargetType, ) *UserTarget`

NewUserTarget instantiates a new UserTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserTargetWithDefaults

`func NewUserTargetWithDefaults() *UserTarget`

NewUserTargetWithDefaults instantiates a new UserTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UserTarget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UserTarget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UserTarget) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *UserTarget) GetType() UserTargetType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UserTarget) GetTypeOk() (*UserTargetType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UserTarget) SetType(v UserTargetType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


