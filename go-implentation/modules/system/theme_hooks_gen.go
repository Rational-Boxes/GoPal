// Code generated from Drupal 11.4.14 by dumping system's hook_theme(); DO NOT EDIT.
// The source is core/modules/system (the Hook classes and, for system, ThemeCommonElements).

package system

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// hookTheme is system's hook_theme() result.
func hookTheme() *phparray.Array {
	return phparray.Of(
		"html", phparray.Of(
			"render element", "html",
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessHtml",
		),
		"page", phparray.Of(
			"render element", "page",
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessPage",
		),
		"page_title", phparray.Of(
			"variables", phparray.Of(
				"title", nil,
			),
		),
		"region", phparray.Of(
			"render element", "elements",
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessRegion",
		),
		"time", phparray.Of(
			"variables", phparray.Of(
				"timestamp", nil,
				"text", nil,
				"attributes", phparray.New(),
			),
			"initial preprocess", "Drupal\\Core\\Datetime\\DatePreprocess:preprocessTime",
		),
		"datetime_form", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Datetime\\DatePreprocess:preprocessDatetimeForm",
		),
		"datetime_wrapper", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Datetime\\DatePreprocess:preprocessDatetimeWrapper",
		),
		"status_messages", phparray.Of(
			"variables", phparray.Of(
				"status_headings", phparray.New(),
				"message_list", nil,
			),
		),
		"links", phparray.Of(
			"variables", phparray.Of(
				"links", phparray.New(),
				"attributes", phparray.Of(
					"class", phparray.List("links"),
				),
				"heading", phparray.New(),
				"set_active_class", false,
			),
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessLinks",
		),
		"dropbutton_wrapper", phparray.Of(
			"variables", phparray.Of(
				"children", nil,
			),
		),
		"image", phparray.Of(
			"variables", phparray.Of(
				"uri", nil,
				"width", nil,
				"height", nil,
				"alt", "",
				"title", nil,
				"attributes", phparray.New(),
				"sizes", nil,
				"srcset", phparray.New(),
				"style_name", nil,
			),
			"initial preprocess", "Drupal\\Core\\Theme\\ImagePreprocess:preprocessImage",
		),
		"breadcrumb", phparray.Of(
			"variables", phparray.Of(
				"links", phparray.New(),
			),
			"initial preprocess", "Drupal\\Core\\Breadcrumb\\BreadcrumbPreprocess:preprocessBreadcrumb",
		),
		"table", phparray.Of(
			"variables", phparray.Of(
				"header", nil,
				"rows", nil,
				"footer", nil,
				"attributes", phparray.New(),
				"caption", nil,
				"colgroups", phparray.New(),
				"sticky", false,
				"responsive", true,
				"empty", "",
			),
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessTable",
		),
		"tablesort_indicator", phparray.Of(
			"variables", phparray.Of(
				"style", nil,
			),
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessTablesortIndicator",
		),
		"mark", phparray.Of(
			"variables", phparray.Of(
				"status", int64(1),
			),
		),
		"item_list", phparray.Of(
			"variables", phparray.Of(
				"items", phparray.New(),
				"title", "",
				"list_type", "ul",
				"wrapper_attributes", phparray.New(),
				"attributes", phparray.New(),
				"empty", nil,
				"context", phparray.New(),
			),
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessItemList",
		),
		"feed_icon", phparray.Of(
			"variables", phparray.Of(
				"url", nil,
				"title", nil,
				"attributes", phparray.New(),
			),
		),
		"progress_bar", phparray.Of(
			"variables", phparray.Of(
				"label", nil,
				"percent", nil,
				"message", nil,
			),
		),
		"indentation", phparray.Of(
			"variables", phparray.Of(
				"size", int64(1),
			),
		),
		"maintenance_page", phparray.Of(
			"render element", "page",
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessMaintenancePage",
		),
		"install_page", phparray.Of(
			"render element", "page",
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessInstallPage",
		),
		"maintenance_task_list", phparray.Of(
			"variables", phparray.Of(
				"items", nil,
				"active", nil,
				"variant", nil,
			),
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessMaintenanceTaskList",
		),
		"authorize_report", phparray.Of(
			"variables", phparray.Of(
				"messages", phparray.New(),
				"attributes", phparray.New(),
			),
			"template", "authorize-report",
			"deprecated", "The \"authorize-report\" template is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. There is no replacement. Use composer to manage the code for your site. See https://www.drupal.org/node/3522119",
		),
		"pager", phparray.Of(
			"render element", "pager",
			"initial preprocess", "Drupal\\Core\\Pager\\PagerPreprocess:preprocessPager",
		),
		"menu", phparray.Of(
			"variables", phparray.Of(
				"menu_name", nil,
				"items", phparray.New(),
				"attributes", phparray.New(),
			),
		),
		"menu_local_task", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Menu\\MenuPreprocess:preprocessMenuLocalTask",
		),
		"menu_local_action", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Menu\\MenuPreprocess:preprocessMenuLocalAction",
		),
		"menu_local_tasks", phparray.Of(
			"variables", phparray.Of(
				"primary", phparray.New(),
				"secondary", phparray.New(),
			),
		),
		"input", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessInput",
		),
		"select", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessSelect",
		),
		"fieldset", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessFieldset",
		),
		"details", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessDetails",
		),
		"radios", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessRadios",
		),
		"checkboxes", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessCheckboxes",
		),
		"form", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessForm",
		),
		"textarea", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessTextArea",
		),
		"form_element", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessFormElement",
		),
		"form_element_label", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessFormElementLabel",
		),
		"vertical_tabs", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Form\\FormPreprocess:preprocessVerticalTabs",
		),
		"container", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Theme\\ThemePreprocess:preprocessContainer",
		),
		"field", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Field\\FieldPreprocess:preprocessField",
		),
		"field_multiple_value_form", phparray.Of(
			"render element", "element",
			"initial preprocess", "Drupal\\Core\\Field\\FieldPreprocess:preprocessFieldMultipleValueForm",
		),
		"off_canvas_page_wrapper", phparray.Of(
			"variables", phparray.Of(
				"children", nil,
			),
		),
		"status_report_grouped", phparray.Of(
			"variables", phparray.Of(
				"grouped_requirements", nil,
				"requirements", nil,
			),
		),
		"block__system_branding_block", phparray.Of(
			"render element", "elements",
			"base hook", "block",
		),
		"block__system_messages_block", phparray.Of(
			"base hook", "block",
		),
		"block__system_menu_block", phparray.Of(
			"render element", "elements",
			"base hook", "block",
		),
		"system_themes_page", phparray.Of(
			"variables", phparray.Of(
				"theme_groups", phparray.New(),
				"theme_group_titles", phparray.New(),
			),
			"initial preprocess", "Drupal\\system\\Theme\\SystemAdminThemePreprocess:preprocessSystemThemesPage",
		),
		"system_config_form", phparray.Of(
			"render element", "form",
		),
		"confirm_form", phparray.Of(
			"render element", "form",
		),
		"system_modules_details", phparray.Of(
			"render element", "form",
			"initial preprocess", "Drupal\\system\\Theme\\SystemAdminThemePreprocess:preprocessSystemModulesDetails",
		),
		"system_modules_uninstall", phparray.Of(
			"render element", "form",
			"initial preprocess", "Drupal\\system\\Theme\\SystemAdminThemePreprocess:preprocessSystemModulesUninstall",
		),
		"status_report_page", phparray.Of(
			"variables", phparray.Of(
				"counters", phparray.New(),
				"general_info", phparray.New(),
				"requirements", nil,
			),
		),
		"status_report", phparray.Of(
			"variables", phparray.Of(
				"grouped_requirements", nil,
				"requirements", nil,
			),
		),
		"status_report_counter", phparray.Of(
			"variables", phparray.Of(
				"amount", nil,
				"text", nil,
				"severity", nil,
			),
		),
		"status_report_general_info", phparray.Of(
			"variables", phparray.Of(
				"drupal", phparray.New(),
				"cron", phparray.New(),
				"database_system", phparray.New(),
				"database_system_version", phparray.New(),
				"php", phparray.New(),
				"php_memory_limit", phparray.New(),
				"webserver", phparray.New(),
			),
		),
		"admin_page", phparray.Of(
			"variables", phparray.Of(
				"blocks", nil,
			),
			"initial preprocess", "Drupal\\system\\Theme\\SystemAdminThemePreprocess:preprocessAdminPage",
		),
		"admin_block", phparray.Of(
			"variables", phparray.Of(
				"block", nil,
				"attributes", phparray.New(),
			),
		),
		"admin_block_content", phparray.Of(
			"variables", phparray.Of(
				"content", nil,
			),
			"initial preprocess", "Drupal\\system\\Theme\\SystemAdminThemePreprocess:preprocessAdminBlockContent",
		),
		"system_admin_index", phparray.Of(
			"variables", phparray.Of(
				"menu_items", nil,
			),
			"initial preprocess", "Drupal\\system\\Theme\\SystemAdminThemePreprocess:preprocessSystemAdminIndex",
		),
		"entity_add_list", phparray.Of(
			"variables", phparray.Of(
				"bundles", phparray.New(),
				"add_bundle_message", nil,
			),
			"template", "entity-add-list",
			"initial preprocess", "Drupal\\system\\Hook\\SystemThemeHooks:preprocessEntityAddList",
		),
		"system_security_advisories_fetch_error_message", phparray.Of(
			"variables", phparray.Of(
				"error_message", phparray.New(),
			),
			"initial preprocess", "Drupal\\system\\Theme\\SystemAdminThemePreprocess:preprocessSystemSecurityAdvisoriesFetchErrorMessage",
		),
		"entity_page_title", phparray.Of(
			"variables", phparray.Of(
				"attributes", phparray.New(),
				"title", nil,
				"entity", nil,
				"view_mode", nil,
			),
		),
	)
}
