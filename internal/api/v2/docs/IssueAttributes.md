# IssueAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorMessage** | Pointer to **string** | Error message associated with the issue. | [optional] 
**ErrorType** | Pointer to **string** | Type of the error that matches the issue. | [optional] 
**FilePath** | Pointer to **string** | Path of the file where the issue occurred. | [optional] 
**FirstSeen** | Pointer to **int64** | Timestamp of the first seen error in milliseconds since the Unix epoch. | [optional] 
**FirstSeenVersion** | Pointer to **string** | The application version (for example, git commit hash) where the issue was first observed. | [optional] 
**FunctionName** | Pointer to **string** | Name of the function where the issue occurred. | [optional] 
**IsCrash** | Pointer to **bool** | Error is a crash. | [optional] 
**Languages** | Pointer to [**[]IssueLanguage**](IssueLanguage.md) | Array of programming languages associated with the issue. | [optional] 
**LastSeen** | Pointer to **int64** | Timestamp of the last seen error in milliseconds since the Unix epoch. | [optional] 
**LastSeenVersion** | Pointer to **string** | The application version (for example, git commit hash) where the issue was last observed. | [optional] 
**Platform** | Pointer to [**IssuePlatform**](IssuePlatform.md) |  | [optional] 
**Service** | Pointer to **string** | Service name. | [optional] 
**State** | Pointer to [**IssueState**](IssueState.md) |  | [optional] 

## Methods

### NewIssueAttributes

`func NewIssueAttributes() *IssueAttributes`

NewIssueAttributes instantiates a new IssueAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssueAttributesWithDefaults

`func NewIssueAttributesWithDefaults() *IssueAttributes`

NewIssueAttributesWithDefaults instantiates a new IssueAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorMessage

`func (o *IssueAttributes) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *IssueAttributes) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *IssueAttributes) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *IssueAttributes) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.

### GetErrorType

`func (o *IssueAttributes) GetErrorType() string`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *IssueAttributes) GetErrorTypeOk() (*string, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *IssueAttributes) SetErrorType(v string)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *IssueAttributes) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.

### GetFilePath

`func (o *IssueAttributes) GetFilePath() string`

GetFilePath returns the FilePath field if non-nil, zero value otherwise.

### GetFilePathOk

`func (o *IssueAttributes) GetFilePathOk() (*string, bool)`

GetFilePathOk returns a tuple with the FilePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilePath

`func (o *IssueAttributes) SetFilePath(v string)`

SetFilePath sets FilePath field to given value.

### HasFilePath

`func (o *IssueAttributes) HasFilePath() bool`

HasFilePath returns a boolean if a field has been set.

### GetFirstSeen

`func (o *IssueAttributes) GetFirstSeen() int64`

GetFirstSeen returns the FirstSeen field if non-nil, zero value otherwise.

### GetFirstSeenOk

`func (o *IssueAttributes) GetFirstSeenOk() (*int64, bool)`

GetFirstSeenOk returns a tuple with the FirstSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstSeen

`func (o *IssueAttributes) SetFirstSeen(v int64)`

SetFirstSeen sets FirstSeen field to given value.

### HasFirstSeen

`func (o *IssueAttributes) HasFirstSeen() bool`

HasFirstSeen returns a boolean if a field has been set.

### GetFirstSeenVersion

`func (o *IssueAttributes) GetFirstSeenVersion() string`

GetFirstSeenVersion returns the FirstSeenVersion field if non-nil, zero value otherwise.

### GetFirstSeenVersionOk

`func (o *IssueAttributes) GetFirstSeenVersionOk() (*string, bool)`

GetFirstSeenVersionOk returns a tuple with the FirstSeenVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstSeenVersion

`func (o *IssueAttributes) SetFirstSeenVersion(v string)`

SetFirstSeenVersion sets FirstSeenVersion field to given value.

### HasFirstSeenVersion

`func (o *IssueAttributes) HasFirstSeenVersion() bool`

HasFirstSeenVersion returns a boolean if a field has been set.

### GetFunctionName

`func (o *IssueAttributes) GetFunctionName() string`

GetFunctionName returns the FunctionName field if non-nil, zero value otherwise.

### GetFunctionNameOk

`func (o *IssueAttributes) GetFunctionNameOk() (*string, bool)`

GetFunctionNameOk returns a tuple with the FunctionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFunctionName

`func (o *IssueAttributes) SetFunctionName(v string)`

SetFunctionName sets FunctionName field to given value.

### HasFunctionName

`func (o *IssueAttributes) HasFunctionName() bool`

HasFunctionName returns a boolean if a field has been set.

### GetIsCrash

`func (o *IssueAttributes) GetIsCrash() bool`

GetIsCrash returns the IsCrash field if non-nil, zero value otherwise.

### GetIsCrashOk

`func (o *IssueAttributes) GetIsCrashOk() (*bool, bool)`

GetIsCrashOk returns a tuple with the IsCrash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCrash

`func (o *IssueAttributes) SetIsCrash(v bool)`

SetIsCrash sets IsCrash field to given value.

### HasIsCrash

`func (o *IssueAttributes) HasIsCrash() bool`

HasIsCrash returns a boolean if a field has been set.

### GetLanguages

`func (o *IssueAttributes) GetLanguages() []IssueLanguage`

GetLanguages returns the Languages field if non-nil, zero value otherwise.

### GetLanguagesOk

`func (o *IssueAttributes) GetLanguagesOk() (*[]IssueLanguage, bool)`

GetLanguagesOk returns a tuple with the Languages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguages

`func (o *IssueAttributes) SetLanguages(v []IssueLanguage)`

SetLanguages sets Languages field to given value.

### HasLanguages

`func (o *IssueAttributes) HasLanguages() bool`

HasLanguages returns a boolean if a field has been set.

### GetLastSeen

`func (o *IssueAttributes) GetLastSeen() int64`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *IssueAttributes) GetLastSeenOk() (*int64, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *IssueAttributes) SetLastSeen(v int64)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *IssueAttributes) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.

### GetLastSeenVersion

`func (o *IssueAttributes) GetLastSeenVersion() string`

GetLastSeenVersion returns the LastSeenVersion field if non-nil, zero value otherwise.

### GetLastSeenVersionOk

`func (o *IssueAttributes) GetLastSeenVersionOk() (*string, bool)`

GetLastSeenVersionOk returns a tuple with the LastSeenVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeenVersion

`func (o *IssueAttributes) SetLastSeenVersion(v string)`

SetLastSeenVersion sets LastSeenVersion field to given value.

### HasLastSeenVersion

`func (o *IssueAttributes) HasLastSeenVersion() bool`

HasLastSeenVersion returns a boolean if a field has been set.

### GetPlatform

`func (o *IssueAttributes) GetPlatform() IssuePlatform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *IssueAttributes) GetPlatformOk() (*IssuePlatform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *IssueAttributes) SetPlatform(v IssuePlatform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *IssueAttributes) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetService

`func (o *IssueAttributes) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *IssueAttributes) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *IssueAttributes) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *IssueAttributes) HasService() bool`

HasService returns a boolean if a field has been set.

### GetState

`func (o *IssueAttributes) GetState() IssueState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *IssueAttributes) GetStateOk() (*IssueState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *IssueAttributes) SetState(v IssueState)`

SetState sets State field to given value.

### HasState

`func (o *IssueAttributes) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


