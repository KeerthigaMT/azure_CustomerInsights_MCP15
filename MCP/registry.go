package main

import (
	"github.com/customerinsightsmanagementclient/mcp-server/config"
	"github.com/customerinsightsmanagementclient/mcp-server/models"
	tools_connectors "github.com/customerinsightsmanagementclient/mcp-server/tools/connectors"
	tools_connectormappings "github.com/customerinsightsmanagementclient/mcp-server/tools/connectormappings"
	tools_profiles "github.com/customerinsightsmanagementclient/mcp-server/tools/profiles"
	tools_widgettypes "github.com/customerinsightsmanagementclient/mcp-server/tools/widgettypes"
	tools_authorizationpolicies "github.com/customerinsightsmanagementclient/mcp-server/tools/authorizationpolicies"
	tools_relationshiplinks "github.com/customerinsightsmanagementclient/mcp-server/tools/relationshiplinks"
	tools_roleassignments "github.com/customerinsightsmanagementclient/mcp-server/tools/roleassignments"
	tools_roles "github.com/customerinsightsmanagementclient/mcp-server/tools/roles"
	tools_predictions "github.com/customerinsightsmanagementclient/mcp-server/tools/predictions"
	tools_views "github.com/customerinsightsmanagementclient/mcp-server/tools/views"
	tools_operations "github.com/customerinsightsmanagementclient/mcp-server/tools/operations"
	tools_kpi "github.com/customerinsightsmanagementclient/mcp-server/tools/kpi"
	tools_links "github.com/customerinsightsmanagementclient/mcp-server/tools/links"
	tools_interactions "github.com/customerinsightsmanagementclient/mcp-server/tools/interactions"
	tools_images "github.com/customerinsightsmanagementclient/mcp-server/tools/images"
	tools_relationships "github.com/customerinsightsmanagementclient/mcp-server/tools/relationships"
	tools_hubs "github.com/customerinsightsmanagementclient/mcp-server/tools/hubs"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_connectors.CreateConnectors_deleteTool(cfg),
		tools_connectors.CreateConnectors_getTool(cfg),
		tools_connectors.CreateConnectors_createorupdateTool(cfg),
		tools_connectormappings.CreateConnectormappings_listbyconnectorTool(cfg),
		tools_profiles.CreateProfiles_getenrichingkpisTool(cfg),
		tools_widgettypes.CreateWidgettypes_getTool(cfg),
		tools_authorizationpolicies.CreateAuthorizationpolicies_getTool(cfg),
		tools_authorizationpolicies.CreateAuthorizationpolicies_createorupdateTool(cfg),
		tools_relationshiplinks.CreateRelationshiplinks_listbyhubTool(cfg),
		tools_roleassignments.CreateRoleassignments_deleteTool(cfg),
		tools_roleassignments.CreateRoleassignments_getTool(cfg),
		tools_roleassignments.CreateRoleassignments_createorupdateTool(cfg),
		tools_roles.CreateRoles_listbyhubTool(cfg),
		tools_predictions.CreatePredictions_getTool(cfg),
		tools_predictions.CreatePredictions_createorupdateTool(cfg),
		tools_predictions.CreatePredictions_deleteTool(cfg),
		tools_views.CreateViews_deleteTool(cfg),
		tools_views.CreateViews_getTool(cfg),
		tools_views.CreateViews_createorupdateTool(cfg),
		tools_relationshiplinks.CreateRelationshiplinks_deleteTool(cfg),
		tools_relationshiplinks.CreateRelationshiplinks_getTool(cfg),
		tools_relationshiplinks.CreateRelationshiplinks_createorupdateTool(cfg),
		tools_connectormappings.CreateConnectormappings_createorupdateTool(cfg),
		tools_connectormappings.CreateConnectormappings_deleteTool(cfg),
		tools_connectormappings.CreateConnectormappings_getTool(cfg),
		tools_profiles.CreateProfiles_listbyhubTool(cfg),
		tools_operations.CreateOperations_listTool(cfg),
		tools_kpi.CreateKpi_reprocessTool(cfg),
		tools_predictions.CreatePredictions_gettrainingresultsTool(cfg),
		tools_authorizationpolicies.CreateAuthorizationpolicies_regeneratesecondarykeyTool(cfg),
		tools_links.CreateLinks_deleteTool(cfg),
		tools_links.CreateLinks_getTool(cfg),
		tools_links.CreateLinks_createorupdateTool(cfg),
		tools_interactions.CreateInteractions_createorupdateTool(cfg),
		tools_interactions.CreateInteractions_getTool(cfg),
		tools_images.CreateImages_getuploadurlforentitytypeTool(cfg),
		tools_relationships.CreateRelationships_listbyhubTool(cfg),
		tools_images.CreateImages_getuploadurlfordataTool(cfg),
		tools_authorizationpolicies.CreateAuthorizationpolicies_regenerateprimarykeyTool(cfg),
		tools_interactions.CreateInteractions_listbyhubTool(cfg),
		tools_views.CreateViews_listbyhubTool(cfg),
		tools_hubs.CreateHubs_listTool(cfg),
		tools_hubs.CreateHubs_deleteTool(cfg),
		tools_hubs.CreateHubs_getTool(cfg),
		tools_hubs.CreateHubs_updateTool(cfg),
		tools_hubs.CreateHubs_createorupdateTool(cfg),
		tools_widgettypes.CreateWidgettypes_listbyhubTool(cfg),
		tools_hubs.CreateHubs_listbyresourcegroupTool(cfg),
		tools_predictions.CreatePredictions_modelstatusTool(cfg),
		tools_roleassignments.CreateRoleassignments_listbyhubTool(cfg),
		tools_interactions.CreateInteractions_suggestrelationshiplinksTool(cfg),
		tools_authorizationpolicies.CreateAuthorizationpolicies_listbyhubTool(cfg),
		tools_kpi.CreateKpi_deleteTool(cfg),
		tools_kpi.CreateKpi_getTool(cfg),
		tools_kpi.CreateKpi_createorupdateTool(cfg),
		tools_relationships.CreateRelationships_getTool(cfg),
		tools_relationships.CreateRelationships_createorupdateTool(cfg),
		tools_relationships.CreateRelationships_deleteTool(cfg),
		tools_connectors.CreateConnectors_listbyhubTool(cfg),
		tools_links.CreateLinks_listbyhubTool(cfg),
		tools_kpi.CreateKpi_listbyhubTool(cfg),
		tools_predictions.CreatePredictions_listbyhubTool(cfg),
		tools_predictions.CreatePredictions_getmodelstatusTool(cfg),
		tools_profiles.CreateProfiles_getTool(cfg),
		tools_profiles.CreateProfiles_createorupdateTool(cfg),
		tools_profiles.CreateProfiles_deleteTool(cfg),
	}
}
