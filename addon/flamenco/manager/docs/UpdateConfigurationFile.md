# UpdateConfigurationFile

configuration optated to update .

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**manager_name** | **str** | Display name of this Flamenco Manager . | 
**listen** | **str** | port for incoming connections . | 
**local_manager_storage_path** | **str** | Path for storing Manager-specific files. | 
**shared_storage_path** | **str** | Shared directory path accessible by both Manager and Workers. | 
**shaman** | **{str: (bool, date, datetime, dict, float, int, list, str, none_type)}** | File storage and checkout system configuration. | 
**task_timeout** | **int** | Maximum time before a task is considered stuck. | 
**worker_timeout** | **int** | Time before a worker is marked offline. | 
**blocklist_threshold** | **int** | Failures allowed before worker is blocklisted from task type. | 
**task_fail_after_soft_fail_count** | **int** | Number of workers that can fail a task before it&#39;s hard-failed. | 
**mqtt** | **{str: (bool, date, datetime, dict, float, int, list, str, none_type)}** | MQTT broker settings for Manager-Worker communication. | 
**variables** | **{str: (bool, date, datetime, dict, float, int, list, str, none_type)}** | Platform-specific variables for job commands. | 
**any string name** | **bool, date, datetime, dict, float, int, list, str, none_type** | any string name can be used but the value must be the correct type | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


