-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

== TestSDLEnterpriseApplyBack default#1
> begin
< ok
> exec
| CREATE TABLE `role` (
| 	`roleid`                 bigint unsigned                           NOT NULL,
| 	`name`                   varchar(255)    DEFAULT ''                NOT NULL,
| 	`type`                   integer         DEFAULT '0'               NOT NULL,
| 	`readonly`               integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (roleid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `role_1` ON `role` (`name`);
< ok 0 0
> exec
|
| CREATE TABLE `users` (
| 	`userid`                 bigint unsigned                           NOT NULL,
| 	`username`               varchar(100)    DEFAULT ''                NOT NULL,
| 	`name`                   varchar(100)    DEFAULT ''                NOT NULL,
| 	`surname`                varchar(100)    DEFAULT ''                NOT NULL,
| 	`passwd`                 varchar(60)     DEFAULT ''                NOT NULL,
| 	`url`                    varchar(2048)   DEFAULT ''                NOT NULL,
| 	`autologin`              integer         DEFAULT '0'               NOT NULL,
| 	`autologout`             varchar(32)     DEFAULT '15m'             NOT NULL,
| 	`lang`                   varchar(7)      DEFAULT 'default'         NOT NULL,
| 	`refresh`                varchar(32)     DEFAULT '30s'             NOT NULL,
| 	`theme`                  varchar(128)    DEFAULT 'default'         NOT NULL,
| 	`attempt_failed`         integer         DEFAULT 0                 NOT NULL,
| 	`attempt_ip`             varchar(39)     DEFAULT ''                NOT NULL,
| 	`attempt_clock`          integer         DEFAULT 0                 NOT NULL,
| 	`rows_per_page`          integer         DEFAULT 50                NOT NULL,
| 	`timezone`               varchar(50)     DEFAULT 'default'         NOT NULL,
| 	`roleid`                 bigint unsigned DEFAULT NULL              NULL,
| 	`userdirectoryid`        bigint unsigned DEFAULT NULL              NULL,
| 	`ts_provisioned`         integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (userid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `users_1` ON `users` (`username`);
< ok 0 0
> exec
|
| CREATE INDEX `users_2` ON `users` (`userdirectoryid`);
< ok 0 0
> exec
|
| CREATE INDEX `users_3` ON `users` (`roleid`);
< ok 0 0
> exec
|
| CREATE TABLE `maintenances` (
| 	`maintenanceid`          bigint unsigned                           NOT NULL,
| 	`name`                   varchar(128)    DEFAULT ''                NOT NULL,
| 	`maintenance_type`       integer         DEFAULT '0'               NOT NULL,
| 	`description`            text                                      NOT NULL,
| 	`active_since`           integer         DEFAULT '0'               NOT NULL,
| 	`active_till`            integer         DEFAULT '0'               NOT NULL,
| 	`tags_evaltype`          integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (maintenanceid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `maintenances_1` ON `maintenances` (`active_since`,`active_till`);
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `maintenances_2` ON `maintenances` (`name`);
< ok 0 0
> exec
|
| CREATE TABLE `hosts` (
| 	`hostid`                 bigint unsigned                           NOT NULL,
| 	`proxyid`                bigint unsigned                           NULL,
| 	`host`                   varchar(128)    DEFAULT ''                NOT NULL,
| 	`status`                 integer         DEFAULT '0'               NOT NULL,
| 	`ipmi_authtype`          integer         DEFAULT '-1'              NOT NULL,
| 	`ipmi_privilege`         integer         DEFAULT '2'               NOT NULL,
| 	`ipmi_username`          varchar(16)     DEFAULT ''                NOT NULL,
| 	`ipmi_password`          varchar(20)     DEFAULT ''                NOT NULL,
| 	`maintenanceid`          bigint unsigned                           NULL,
| 	`maintenance_status`     integer         DEFAULT '0'               NOT NULL,
| 	`maintenance_type`       integer         DEFAULT '0'               NOT NULL,
| 	`maintenance_from`       integer         DEFAULT '0'               NOT NULL,
| 	`name`                   varchar(128)    DEFAULT ''                NOT NULL,
| 	`flags`                  integer         DEFAULT '0'               NOT NULL,
| 	`templateid`             bigint unsigned                           NULL,
| 	`description`            text                                      NOT NULL,
| 	`tls_connect`            integer         DEFAULT '1'               NOT NULL,
| 	`tls_accept`             integer         DEFAULT '1'               NOT NULL,
| 	`tls_issuer`             varchar(1024)   DEFAULT ''                NOT NULL,
| 	`tls_subject`            varchar(1024)   DEFAULT ''                NOT NULL,
| 	`tls_psk_identity`       varchar(128)    DEFAULT ''                NOT NULL,
| 	`tls_psk`                varchar(512)    DEFAULT ''                NOT NULL,
| 	`discover`               integer         DEFAULT '0'               NOT NULL,
| 	`custom_interfaces`      integer         DEFAULT '0'               NOT NULL,
| 	`uuid`                   varchar(32)     DEFAULT ''                NOT NULL,
| 	`name_upper`             varchar(128)    DEFAULT ''                NOT NULL,
| 	`vendor_name`            varchar(64)     DEFAULT ''                NOT NULL,
| 	`vendor_version`         varchar(32)     DEFAULT ''                NOT NULL,
| 	`proxy_groupid`          bigint unsigned                           NULL,
| 	`monitored_by`           integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (hostid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `hosts_1` ON `hosts` (`host`);
< ok 0 0
> exec
|
| CREATE INDEX `hosts_2` ON `hosts` (`status`);
< ok 0 0
> exec
|
| CREATE INDEX `hosts_3` ON `hosts` (`proxyid`);
< ok 0 0
> exec
|
| CREATE INDEX `hosts_4` ON `hosts` (`name`);
< ok 0 0
> exec
|
| CREATE INDEX `hosts_5` ON `hosts` (`maintenanceid`);
< ok 0 0
> exec
|
| CREATE INDEX `hosts_6` ON `hosts` (`name_upper`);
< ok 0 0
> exec
|
| CREATE INDEX `hosts_7` ON `hosts` (`templateid`);
< ok 0 0
> exec
|
| CREATE INDEX `hosts_8` ON `hosts` (`proxy_groupid`);
< ok 0 0
> exec
|
| CREATE TABLE `hstgrp` (
| 	`groupid`                bigint unsigned                           NOT NULL,
| 	`name`                   varchar(255)    DEFAULT ''                NOT NULL,
| 	`flags`                  integer         DEFAULT '0'               NOT NULL,
| 	`uuid`                   varchar(32)     DEFAULT ''                NOT NULL,
| 	`type`                   integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (groupid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `hstgrp_1` ON `hstgrp` (`type`,`name`);
< ok 0 0
> exec
|
| CREATE TABLE `drules` (
| 	`druleid`                bigint unsigned                           NOT NULL,
| 	`proxyid`                bigint unsigned                           NULL,
| 	`name`                   varchar(255)    DEFAULT ''                NOT NULL,
| 	`iprange`                varchar(2048)   DEFAULT ''                NOT NULL,
| 	`delay`                  varchar(255)    DEFAULT '1h'              NOT NULL,
| 	`status`                 integer         DEFAULT '0'               NOT NULL,
| 	`concurrency_max`        integer         DEFAULT '0'               NOT NULL,
| 	`error`                  varchar(2048)   DEFAULT ''                NOT NULL,
| 	PRIMARY KEY (druleid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `drules_1` ON `drules` (`proxyid`);
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `drules_2` ON `drules` (`name`);
< ok 0 0
> exec
|
| CREATE TABLE `dchecks` (
| 	`dcheckid`               bigint unsigned                           NOT NULL,
| 	`druleid`                bigint unsigned                           NOT NULL,
| 	`type`                   integer         DEFAULT '0'               NOT NULL,
| 	`key_`                   varchar(2048)   DEFAULT ''                NOT NULL,
| 	`snmp_community`         varchar(255)    DEFAULT ''                NOT NULL,
| 	`ports`                  varchar(255)    DEFAULT '0'               NOT NULL,
| 	`snmpv3_securityname`    varchar(64)     DEFAULT ''                NOT NULL,
| 	`snmpv3_securitylevel`   integer         DEFAULT '0'               NOT NULL,
| 	`snmpv3_authpassphrase`  varchar(64)     DEFAULT ''                NOT NULL,
| 	`snmpv3_privpassphrase`  varchar(64)     DEFAULT ''                NOT NULL,
| 	`uniq`                   integer         DEFAULT '0'               NOT NULL,
| 	`snmpv3_authprotocol`    integer         DEFAULT '0'               NOT NULL,
| 	`snmpv3_privprotocol`    integer         DEFAULT '0'               NOT NULL,
| 	`snmpv3_contextname`     varchar(255)    DEFAULT ''                NOT NULL,
| 	`host_source`            integer         DEFAULT '1'               NOT NULL,
| 	`name_source`            integer         DEFAULT '0'               NOT NULL,
| 	`allow_redirect`         integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (dcheckid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `dchecks_1` ON `dchecks` (`druleid`,`host_source`,`name_source`);
< ok 0 0
> exec
|
| CREATE TABLE `interface` (
| 	`interfaceid`            bigint unsigned                           NOT NULL,
| 	`hostid`                 bigint unsigned                           NOT NULL,
| 	`main`                   integer         DEFAULT '0'               NOT NULL,
| 	`type`                   integer         DEFAULT '1'               NOT NULL,
| 	`useip`                  integer         DEFAULT '1'               NOT NULL,
| 	`ip`                     varchar(64)     DEFAULT '127.0.0.1'       NOT NULL,
| 	`dns`                    varchar(255)    DEFAULT ''                NOT NULL,
| 	`port`                   varchar(64)     DEFAULT '10050'           NOT NULL,
| 	`available`              integer         DEFAULT '0'               NOT NULL,
| 	`error`                  varchar(2048)   DEFAULT ''                NOT NULL,
| 	`errors_from`            integer         DEFAULT '0'               NOT NULL,
| 	`disable_until`          integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (interfaceid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `interface_1` ON `interface` (`hostid`,`type`);
< ok 0 0
> exec
|
| CREATE INDEX `interface_2` ON `interface` (`ip`,`dns`);
< ok 0 0
> exec
|
| CREATE INDEX `interface_3` ON `interface` (`available`);
< ok 0 0
> exec
|
| CREATE TABLE `valuemap` (
| 	`valuemapid`             bigint unsigned                           NOT NULL,
| 	`hostid`                 bigint unsigned                           NOT NULL,
| 	`name`                   varchar(64)     DEFAULT ''                NOT NULL,
| 	`uuid`                   varchar(32)     DEFAULT ''                NOT NULL,
| 	PRIMARY KEY (valuemapid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `valuemap_1` ON `valuemap` (`hostid`,`name`);
< ok 0 0
> exec
|
| CREATE TABLE `items` (
| 	`itemid`                 bigint unsigned                           NOT NULL,
| 	`type`                   integer         DEFAULT '0'               NOT NULL,
| 	`snmp_oid`               varchar(512)    DEFAULT ''                NOT NULL,
| 	`hostid`                 bigint unsigned                           NOT NULL,
| 	`name`                   varchar(255)    DEFAULT ''                NOT NULL,
| 	`key_`                   varchar(2048)   DEFAULT ''                NOT NULL,
| 	`delay`                  varchar(1024)   DEFAULT '0'               NOT NULL,
| 	`history`                varchar(255)    DEFAULT '31d'             NOT NULL,
| 	`trends`                 varchar(255)    DEFAULT '365d'            NOT NULL,
| 	`status`                 integer         DEFAULT '0'               NOT NULL,
| 	`value_type`             integer         DEFAULT '0'               NOT NULL,
| 	`trapper_hosts`          varchar(255)    DEFAULT ''                NOT NULL,
| 	`units`                  varchar(255)    DEFAULT ''                NOT NULL,
| 	`formula`                varchar(255)    DEFAULT ''                NOT NULL,
| 	`logtimefmt`             varchar(64)     DEFAULT ''                NOT NULL,
| 	`templateid`             bigint unsigned                           NULL,
| 	`valuemapid`             bigint unsigned                           NULL,
| 	`params`                 text                                      NOT NULL,
| 	`ipmi_sensor`            varchar(128)    DEFAULT ''                NOT NULL,
| 	`authtype`               integer         DEFAULT '0'               NOT NULL,
| 	`username`               varchar(255)    DEFAULT ''                NOT NULL,
| 	`password`               varchar(255)    DEFAULT ''                NOT NULL,
| 	`publickey`              varchar(64)     DEFAULT ''                NOT NULL,
| 	`privatekey`             varchar(64)     DEFAULT ''                NOT NULL,
| 	`flags`                  integer         DEFAULT '0'               NOT NULL,
| 	`interfaceid`            bigint unsigned                           NULL,
| 	`description`            text                                      NOT NULL,
| 	`inventory_link`         integer         DEFAULT '0'               NOT NULL,
| 	`lifetime`               varchar(255)    DEFAULT '7d'              NOT NULL,
| 	`evaltype`               integer         DEFAULT '0'               NOT NULL,
| 	`jmx_endpoint`           varchar(255)    DEFAULT ''                NOT NULL,
| 	`master_itemid`          bigint unsigned                           NULL,
| 	`timeout`                varchar(255)    DEFAULT ''                NOT NULL,
| 	`url`                    varchar(2048)   DEFAULT ''                NOT NULL,
| 	`query_fields`           text                                      NOT NULL,
| 	`posts`                  text                                      NOT NULL,
| 	`status_codes`           varchar(255)    DEFAULT '200'             NOT NULL,
| 	`follow_redirects`       integer         DEFAULT '1'               NOT NULL,
| 	`post_type`              integer         DEFAULT '0'               NOT NULL,
| 	`http_proxy`             varchar(255)    DEFAULT ''                NOT NULL,
| 	`headers`                text                                      NOT NULL,
| 	`retrieve_mode`          integer         DEFAULT '0'               NOT NULL,
| 	`request_method`         integer         DEFAULT '0'               NOT NULL,
| 	`output_format`          integer         DEFAULT '0'               NOT NULL,
| 	`ssl_cert_file`          varchar(255)    DEFAULT ''                NOT NULL,
| 	`ssl_key_file`           varchar(255)    DEFAULT ''                NOT NULL,
| 	`ssl_key_password`       varchar(64)     DEFAULT ''                NOT NULL,
| 	`verify_peer`            integer         DEFAULT '0'               NOT NULL,
| 	`verify_host`            integer         DEFAULT '0'               NOT NULL,
| 	`allow_traps`            integer         DEFAULT '0'               NOT NULL,
| 	`discover`               integer         DEFAULT '0'               NOT NULL,
| 	`uuid`                   varchar(32)     DEFAULT ''                NOT NULL,
| 	`lifetime_type`          integer         DEFAULT '0'               NOT NULL,
| 	`enabled_lifetime_type`  integer         DEFAULT '2'               NOT NULL,
| 	`enabled_lifetime`       varchar(255)    DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (itemid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `items_1` ON `items` (`hostid`,`key_`(764));
< ok 0 0
> exec
|
| CREATE INDEX `items_3` ON `items` (`status`);
< ok 0 0
> exec
|
| CREATE INDEX `items_4` ON `items` (`templateid`);
< ok 0 0
> exec
|
| CREATE INDEX `items_5` ON `items` (`valuemapid`);
< ok 0 0
> exec
|
| CREATE INDEX `items_6` ON `items` (`interfaceid`);
< ok 0 0
> exec
|
| CREATE INDEX `items_7` ON `items` (`master_itemid`);
< ok 0 0
> exec
|
| CREATE INDEX `items_8` ON `items` (`key_`(768));
< ok 0 0
> exec
|
| CREATE TABLE `media_type` (
| 	`mediatypeid`            bigint unsigned                           NOT NULL,
| 	`type`                   integer         DEFAULT '0'               NOT NULL,
| 	`name`                   varchar(100)    DEFAULT ''                NOT NULL,
| 	`smtp_server`            varchar(255)    DEFAULT ''                NOT NULL,
| 	`smtp_helo`              varchar(255)    DEFAULT ''                NOT NULL,
| 	`smtp_email`             varchar(255)    DEFAULT ''                NOT NULL,
| 	`exec_path`              varchar(255)    DEFAULT ''                NOT NULL,
| 	`gsm_modem`              varchar(255)    DEFAULT ''                NOT NULL,
| 	`username`               varchar(255)    DEFAULT ''                NOT NULL,
| 	`passwd`                 varchar(255)    DEFAULT ''                NOT NULL,
| 	`status`                 integer         DEFAULT '1'               NOT NULL,
| 	`smtp_port`              integer         DEFAULT '25'              NOT NULL,
| 	`smtp_security`          integer         DEFAULT '0'               NOT NULL,
| 	`smtp_verify_peer`       integer         DEFAULT '0'               NOT NULL,
| 	`smtp_verify_host`       integer         DEFAULT '0'               NOT NULL,
| 	`smtp_authentication`    integer         DEFAULT '0'               NOT NULL,
| 	`maxsessions`            integer         DEFAULT '1'               NOT NULL,
| 	`maxattempts`            integer         DEFAULT '3'               NOT NULL,
| 	`attempt_interval`       varchar(32)     DEFAULT '10s'             NOT NULL,
| 	`message_format`         integer         DEFAULT '1'               NOT NULL,
| 	`script`                 text                                      NOT NULL,
| 	`timeout`                varchar(32)     DEFAULT '30s'             NOT NULL,
| 	`process_tags`           integer         DEFAULT '0'               NOT NULL,
| 	`show_event_menu`        integer         DEFAULT '0'               NOT NULL,
| 	`event_menu_url`         varchar(2048)   DEFAULT ''                NOT NULL,
| 	`event_menu_name`        varchar(255)    DEFAULT ''                NOT NULL,
| 	`description`            text                                      NOT NULL,
| 	`provider`               integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (mediatypeid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `media_type_1` ON `media_type` (`name`);
< ok 0 0
> exec
|
| CREATE TABLE `hosts_groups` (
| 	`hostgroupid`            bigint unsigned                           NOT NULL,
| 	`hostid`                 bigint unsigned                           NOT NULL,
| 	`groupid`                bigint unsigned                           NOT NULL,
| 	PRIMARY KEY (hostgroupid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `hosts_groups_1` ON `hosts_groups` (`hostid`,`groupid`);
< ok 0 0
> exec
|
| CREATE INDEX `hosts_groups_2` ON `hosts_groups` (`groupid`);
< ok 0 0
> exec
|
| CREATE TABLE `media` (
| 	`mediaid`                bigint unsigned                           NOT NULL,
| 	`userid`                 bigint unsigned                           NOT NULL,
| 	`mediatypeid`            bigint unsigned                           NOT NULL,
| 	`sendto`                 varchar(1024)   DEFAULT ''                NOT NULL,
| 	`active`                 integer         DEFAULT '0'               NOT NULL,
| 	`severity`               integer         DEFAULT '63'              NOT NULL,
| 	`period`                 varchar(1024)   DEFAULT '1-7,00:00-24:00' NOT NULL,
| 	`userdirectory_mediaid`  bigint unsigned DEFAULT NULL              NULL,
| 	PRIMARY KEY (mediaid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `media_1` ON `media` (`userid`);
< ok 0 0
> exec
|
| CREATE INDEX `media_2` ON `media` (`mediatypeid`);
< ok 0 0
> exec
|
| CREATE INDEX `media_3` ON `media` (`userdirectory_mediaid`);
< ok 0 0
> exec
|
| CREATE TABLE `item_preproc` (
| 	`item_preprocid`         bigint unsigned                           NOT NULL,
| 	`itemid`                 bigint unsigned                           NOT NULL,
| 	`step`                   integer         DEFAULT '0'               NOT NULL,
| 	`type`                   integer         DEFAULT '0'               NOT NULL,
| 	`params`                 text                                      NOT NULL,
| 	`error_handler`          integer         DEFAULT '0'               NOT NULL,
| 	`error_handler_params`   varchar(255)    DEFAULT ''                NOT NULL,
| 	PRIMARY KEY (item_preprocid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `item_preproc_1` ON `item_preproc` (`itemid`,`step`);
< ok 0 0
> exec
|
| CREATE TABLE `item_tag` (
| 	`itemtagid`              bigint unsigned                           NOT NULL,
| 	`itemid`                 bigint unsigned                           NOT NULL,
| 	`tag`                    varchar(255)    DEFAULT ''                NOT NULL,
| 	`value`                  varchar(255)    DEFAULT ''                NOT NULL,
| 	PRIMARY KEY (itemtagid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `item_tag_1` ON `item_tag` (`itemid`);
< ok 0 0
> exec
|
| CREATE TABLE `host_rtdata` (
| 	`hostid`                 bigint unsigned                           NOT NULL,
| 	`active_available`       integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (hostid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE TABLE `changelog` (
| 	`changelogid`            bigint unsigned                           NOT NULL auto_increment,
| 	`object`                 integer         DEFAULT '0'               NOT NULL,
| 	`objectid`               bigint unsigned                           NOT NULL,
| 	`operation`              integer         DEFAULT '0'               NOT NULL,
| 	`clock`                  integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (changelogid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `changelog_1` ON `changelog` (`clock`);
< ok 0 0
> exec
|
| CREATE TABLE `connector` (
| 	`connectorid`            bigint unsigned                           NOT NULL,
| 	`name`                   varchar(255)    DEFAULT ''                NOT NULL,
| 	`protocol`               integer         DEFAULT '0'               NOT NULL,
| 	`data_type`              integer         DEFAULT '0'               NOT NULL,
| 	`url`                    varchar(2048)   DEFAULT ''                NOT NULL,
| 	`max_records`            integer         DEFAULT '0'               NOT NULL,
| 	`max_senders`            integer         DEFAULT '1'               NOT NULL,
| 	`max_attempts`           integer         DEFAULT '1'               NOT NULL,
| 	`timeout`                varchar(255)    DEFAULT '5s'              NOT NULL,
| 	`http_proxy`             varchar(255)    DEFAULT ''                NOT NULL,
| 	`authtype`               integer         DEFAULT '0'               NOT NULL,
| 	`username`               varchar(255)    DEFAULT ''                NOT NULL,
| 	`password`               varchar(255)    DEFAULT ''                NOT NULL,
| 	`token`                  varchar(128)    DEFAULT ''                NOT NULL,
| 	`verify_peer`            integer         DEFAULT '1'               NOT NULL,
| 	`verify_host`            integer         DEFAULT '1'               NOT NULL,
| 	`ssl_cert_file`          varchar(255)    DEFAULT ''                NOT NULL,
| 	`ssl_key_file`           varchar(255)    DEFAULT ''                NOT NULL,
| 	`ssl_key_password`       varchar(64)     DEFAULT ''                NOT NULL,
| 	`description`            text                                      NOT NULL,
| 	`status`                 integer         DEFAULT '1'               NOT NULL,
| 	`tags_evaltype`          integer         DEFAULT '0'               NOT NULL,
| 	`item_value_type`        integer         DEFAULT '31'              NOT NULL,
| 	`attempt_interval`       varchar(32)     DEFAULT '5s'              NOT NULL,
| 	PRIMARY KEY (connectorid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `connector_1` ON `connector` (`name`);
< ok 0 0
> exec
|
| CREATE TABLE `connector_tag` (
| 	`connector_tagid`        bigint unsigned                           NOT NULL,
| 	`connectorid`            bigint unsigned                           NOT NULL,
| 	`tag`                    varchar(255)    DEFAULT ''                NOT NULL,
| 	`operator`               integer         DEFAULT '0'               NOT NULL,
| 	`value`                  varchar(255)    DEFAULT ''                NOT NULL,
| 	PRIMARY KEY (connector_tagid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE INDEX `connector_tag_1` ON `connector_tag` (`connectorid`);
< ok 0 0
> exec
|
| CREATE TABLE `proxy` (
| 	`proxyid`                bigint unsigned                           NOT NULL,
| 	`name`                   varchar(128)    DEFAULT ''                NOT NULL,
| 	`operating_mode`         integer         DEFAULT '0'               NOT NULL,
| 	`description`            text                                      NOT NULL,
| 	`tls_connect`            integer         DEFAULT '1'               NOT NULL,
| 	`tls_accept`             integer         DEFAULT '1'               NOT NULL,
| 	`tls_issuer`             varchar(1024)   DEFAULT ''                NOT NULL,
| 	`tls_subject`            varchar(1024)   DEFAULT ''                NOT NULL,
| 	`tls_psk_identity`       varchar(128)    DEFAULT ''                NOT NULL,
| 	`tls_psk`                varchar(512)    DEFAULT ''                NOT NULL,
| 	`allowed_addresses`      varchar(255)    DEFAULT ''                NOT NULL,
| 	`address`                varchar(255)    DEFAULT '127.0.0.1'       NOT NULL,
| 	`port`                   varchar(64)     DEFAULT '10051'           NOT NULL,
| 	`custom_timeouts`        integer         DEFAULT '0'               NOT NULL,
| 	`timeout_zabbix_agent`   varchar(255)    DEFAULT ''                NOT NULL,
| 	`timeout_simple_check`   varchar(255)    DEFAULT ''                NOT NULL,
| 	`timeout_snmp_agent`     varchar(255)    DEFAULT ''                NOT NULL,
| 	`timeout_external_check` varchar(255)    DEFAULT ''                NOT NULL,
| 	`timeout_db_monitor`     varchar(255)    DEFAULT ''                NOT NULL,
| 	`timeout_http_agent`     varchar(255)    DEFAULT ''                NOT NULL,
| 	`timeout_ssh_agent`      varchar(255)    DEFAULT ''                NOT NULL,
| 	`timeout_telnet_agent`   varchar(255)    DEFAULT ''                NOT NULL,
| 	`timeout_script`         varchar(255)    DEFAULT ''                NOT NULL,
| 	`local_address`          varchar(255)    DEFAULT ''                NOT NULL,
| 	`local_port`             varchar(64)     DEFAULT '10051'           NOT NULL,
| 	`proxy_groupid`          bigint unsigned                           NULL,
| 	`timeout_browser`        varchar(255)    DEFAULT ''                NOT NULL,
| 	PRIMARY KEY (proxyid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE UNIQUE INDEX `proxy_1` ON `proxy` (`name`);
< ok 0 0
> exec
|
| CREATE INDEX `proxy_2` ON `proxy` (`proxy_groupid`);
< ok 0 0
> exec
|
| CREATE TABLE `proxy_rtdata` (
| 	`proxyid`                bigint unsigned                           NOT NULL,
| 	`lastaccess`             integer         DEFAULT '0'               NOT NULL,
| 	`version`                integer         DEFAULT '0'               NOT NULL,
| 	`compatibility`          integer         DEFAULT '0'               NOT NULL,
| 	`state`                  integer         DEFAULT '0'               NOT NULL,
| 	PRIMARY KEY (proxyid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| CREATE TABLE `proxy_group` (
| 	`proxy_groupid`          bigint unsigned                           NOT NULL,
| 	`name`                   varchar(255)    DEFAULT ''                NOT NULL,
| 	`description`            text                                      NOT NULL,
| 	`failover_delay`         varchar(255)    DEFAULT '1m'              NOT NULL,
| 	`min_online`             varchar(255)    DEFAULT '1'               NOT NULL,
| 	PRIMARY KEY (proxy_groupid)
| ) ENGINE=InnoDB;
< ok 0 0
> exec
|
| create trigger hosts_insert after insert on hosts
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (1,new.hostid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger hosts_update after update on hosts
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger hosts_delete before delete on hosts
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger hosts_name_upper_insert
| before insert on hosts for each row
| set new.name_upper=upper(new.name)
| ;
< ok 0 0
> exec
|
| create trigger hosts_name_upper_update
| before update on hosts for each row
| begin
| if new.name<>old.name
| then
| set new.name_upper=upper(new.name);
| end if;
| end;
< ok 0 0
> exec
|
| create trigger drules_insert after insert on drules
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (9,new.druleid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger drules_update after update on drules
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger drules_delete before delete on drules
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger dchecks_insert after insert on dchecks
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (10,new.dcheckid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger dchecks_update after update on dchecks
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger dchecks_delete before delete on dchecks
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger items_insert after insert on items
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (3,new.itemid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger items_update after update on items
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger items_delete before delete on items
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger item_preproc_insert after insert on item_preproc
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (8,new.item_preprocid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger item_preproc_update after update on item_preproc
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger item_preproc_delete before delete on item_preproc
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger item_tag_insert after insert on item_tag
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (4,new.itemtagid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger item_tag_update after update on item_tag
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger item_tag_delete before delete on item_tag
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger connector_insert after insert on connector
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (17,new.connectorid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger connector_update after update on connector
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger connector_delete before delete on connector
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger connector_tag_insert after insert on connector_tag
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (18,new.connector_tagid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger connector_tag_update after update on connector_tag
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger connector_tag_delete before delete on connector_tag
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger proxy_insert after insert on proxy
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (19,new.proxyid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger proxy_update after update on proxy
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger proxy_delete before delete on proxy
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,3,unix_timestamp());
< ok 0 0
> exec
|
| create trigger proxy_group_insert after insert on proxy_group
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (20,new.proxy_groupid,1,unix_timestamp());
< ok 0 0
> exec
|
| create trigger proxy_group_update after update on proxy_group
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,2,unix_timestamp());
< ok 0 0
> exec
|
| create trigger proxy_group_delete before delete on proxy_group
| for each row
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,3,unix_timestamp());
< ok 0 0
> exec
|
| ALTER TABLE `users` ADD CONSTRAINT `c_users_1` FOREIGN KEY (`roleid`) REFERENCES `role` (`roleid`) ON DELETE CASCADE;
< ok 0 0
> exec
|
| ALTER TABLE `hosts` ADD CONSTRAINT `c_hosts_1` FOREIGN KEY (`proxyid`) REFERENCES `proxy` (`proxyid`);
< ok 0 0
> exec
|
| ALTER TABLE `hosts` ADD CONSTRAINT `c_hosts_2` FOREIGN KEY (`maintenanceid`) REFERENCES `maintenances` (`maintenanceid`);
< ok 0 0
> exec
|
| ALTER TABLE `hosts` ADD CONSTRAINT `c_hosts_3` FOREIGN KEY (`templateid`) REFERENCES `hosts` (`hostid`);
< ok 0 0
> exec
|
| ALTER TABLE `hosts` ADD CONSTRAINT `c_hosts_4` FOREIGN KEY (`proxy_groupid`) REFERENCES `proxy_group` (`proxy_groupid`);
< ok 0 0
> exec
|
| ALTER TABLE `drules` ADD CONSTRAINT `c_drules_1` FOREIGN KEY (`proxyid`) REFERENCES `proxy` (`proxyid`);
< ok 0 0
> exec
|
| ALTER TABLE `dchecks` ADD CONSTRAINT `c_dchecks_1` FOREIGN KEY (`druleid`) REFERENCES `drules` (`druleid`);
< ok 0 0
> exec
|
| ALTER TABLE `interface` ADD CONSTRAINT `c_interface_1` FOREIGN KEY (`hostid`) REFERENCES `hosts` (`hostid`) ON DELETE CASCADE;
< ok 0 0
> exec
|
| ALTER TABLE `valuemap` ADD CONSTRAINT `c_valuemap_1` FOREIGN KEY (`hostid`) REFERENCES `hosts` (`hostid`) ON DELETE CASCADE;
< ok 0 0
> exec
|
| ALTER TABLE `items` ADD CONSTRAINT `c_items_1` FOREIGN KEY (`hostid`) REFERENCES `hosts` (`hostid`);
< ok 0 0
> exec
|
| ALTER TABLE `items` ADD CONSTRAINT `c_items_2` FOREIGN KEY (`templateid`) REFERENCES `items` (`itemid`);
< ok 0 0
> exec
|
| ALTER TABLE `items` ADD CONSTRAINT `c_items_3` FOREIGN KEY (`valuemapid`) REFERENCES `valuemap` (`valuemapid`);
< ok 0 0
> exec
|
| ALTER TABLE `items` ADD CONSTRAINT `c_items_4` FOREIGN KEY (`interfaceid`) REFERENCES `interface` (`interfaceid`);
< ok 0 0
> exec
|
| ALTER TABLE `items` ADD CONSTRAINT `c_items_5` FOREIGN KEY (`master_itemid`) REFERENCES `items` (`itemid`);
< ok 0 0
> exec
|
| ALTER TABLE `hosts_groups` ADD CONSTRAINT `c_hosts_groups_1` FOREIGN KEY (`hostid`) REFERENCES `hosts` (`hostid`) ON DELETE CASCADE;
< ok 0 0
> exec
|
| ALTER TABLE `hosts_groups` ADD CONSTRAINT `c_hosts_groups_2` FOREIGN KEY (`groupid`) REFERENCES `hstgrp` (`groupid`) ON DELETE CASCADE;
< ok 0 0
> exec
|
| ALTER TABLE `media` ADD CONSTRAINT `c_media_1` FOREIGN KEY (`userid`) REFERENCES `users` (`userid`) ON DELETE CASCADE;
< ok 0 0
> exec
|
| ALTER TABLE `media` ADD CONSTRAINT `c_media_2` FOREIGN KEY (`mediatypeid`) REFERENCES `media_type` (`mediatypeid`) ON DELETE CASCADE;
< ok 0 0
> exec
|
| ALTER TABLE `item_preproc` ADD CONSTRAINT `c_item_preproc_1` FOREIGN KEY (`itemid`) REFERENCES `items` (`itemid`);
< ok 0 0
> exec
|
| ALTER TABLE `item_tag` ADD CONSTRAINT `c_item_tag_1` FOREIGN KEY (`itemid`) REFERENCES `items` (`itemid`);
< ok 0 0
> exec
|
| ALTER TABLE `host_rtdata` ADD CONSTRAINT `c_host_rtdata_1` FOREIGN KEY (`hostid`) REFERENCES `hosts` (`hostid`) ON DELETE CASCADE;
< ok 0 0
> exec
|
| ALTER TABLE `connector_tag` ADD CONSTRAINT `c_connector_tag_1` FOREIGN KEY (`connectorid`) REFERENCES `connector` (`connectorid`);
< ok 0 0
> exec
|
| ALTER TABLE `proxy` ADD CONSTRAINT `c_proxy_1` FOREIGN KEY (`proxy_groupid`) REFERENCES `proxy_group` (`proxy_groupid`);
< ok 0 0
> exec
|
| ALTER TABLE `proxy_rtdata` ADD CONSTRAINT `c_proxy_rtdata_1` FOREIGN KEY (`proxyid`) REFERENCES `proxy` (`proxyid`) ON DELETE CASCADE;
< ok 0 0
> commit
< ok

== TestSDLEnterpriseApplyBack default#2
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.0.46
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				INDEX_NAME,
| 				COLUMN_NAME,
| 				COLLATION,
| 				IFNULL(SUB_PART, -1),
| 				EXPRESSION,
| 				SEQ_IN_INDEX,
| 				INDEX_TYPE,
| 				NON_UNIQUE,
| 				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
| 				INDEX_COMMENT
| 			FROM information_schema.STATISTICS
| 			WHERE TABLE_SCHEMA = ?
| 			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "EXPRESSION" "TEXT"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "INT" "int32"
< column "CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END" "INT" "int32"
< column "INDEX_COMMENT" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| changelog_1
: bytes
| clock
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| changelog
: bytes
| PRIMARY
: bytes
| changelogid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| connector_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| PRIMARY
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| connector_tag_1
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| PRIMARY
: bytes
| connector_tagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| host_source
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| name_source
: bytes
| A
: int64 -1
: null
: int64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| PRIMARY
: bytes
| dcheckid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_1
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| PRIMARY
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| host_rtdata
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_1
: bytes
| host
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_2
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_3
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_4
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_5
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_6
: bytes
| name_upper
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_7
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_8
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_2
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| PRIMARY
: bytes
| hostgroupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| PRIMARY
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| ip
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| dns
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_3
: bytes
| available
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| PRIMARY
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| step
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| PRIMARY
: bytes
| item_preprocid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| item_tag_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| PRIMARY
: bytes
| itemtagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| key_
: bytes
| A
: int64 764
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_3
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_4
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_5
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_6
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_7
: bytes
| master_itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_8
: bytes
| key_
: bytes
| A
: int64 768
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| PRIMARY
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_since
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_till
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| PRIMARY
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_1
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_2
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_3
: bytes
| userdirectory_mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| PRIMARY
: bytes
| mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| media_type_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| PRIMARY
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_2
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| proxy_group
: bytes
| PRIMARY
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy_rtdata
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| PRIMARY
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| role_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| PRIMARY
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_1
: bytes
| username
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_2
: bytes
| userdirectoryid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_3
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| PRIMARY
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA,
| 			SRS_ID
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED INT" "uint32"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "TEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "TEXT" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "BLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< column "SRS_ID" "UNSIGNED INT"
< row
: bytes
| changelog
: bytes
| changelogid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| auto_increment
: null
< row
: bytes
| changelog
: bytes
| object
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| objectid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| operation
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| clock
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| connectorid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| protocol
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| data_type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| url
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_records
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_senders
: int64 7
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_attempts
: int64 8
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| timeout
: int64 9
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| http_proxy
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| authtype
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| username
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| password
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| token
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_peer
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_host
: int64 16
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_cert_file
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_file
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_password
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| description
: int64 20
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| status
: int64 21
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| tags_evaltype
: int64 22
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| item_value_type
: int64 23
: bytes
| '31'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| attempt_interval
: int64 24
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connector_tagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connectorid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| operator
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| value
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| dcheckid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| druleid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| key_
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmp_community
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| ports
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securityname
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securitylevel
: int64 8
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authpassphrase
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privpassphrase
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| uniq
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authprotocol
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privprotocol
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_contextname
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| host_source
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| name_source
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| allow_redirect
: int64 17
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| druleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| iprange
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| delay
: int64 5
: bytes
| '1h'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| status
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| concurrency_max
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| error
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| active_available
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| host
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| status
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_authtype
: int64 5
: bytes
| '-1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_privilege
: int64 6
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_username
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(16)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_password
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenanceid
: int64 9
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_from
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| flags
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| templateid
: int64 15
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| description
: int64 16
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_connect
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_accept
: int64 18
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_issuer
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_subject
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk_identity
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| discover
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| custom_interfaces
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| uuid
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name_upper
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_name
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_version
: int64 28
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxy_groupid
: int64 29
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| monitored_by
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostgroupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| groupid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| flags
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| type
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| interfaceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| main
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| type
: int64 4
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| useip
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| ip
: int64 6
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| dns
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| port
: int64 8
: bytes
| '10050'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| available
: int64 9
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| error
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| errors_from
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| disable_until
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| item_preprocid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| step
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| params
: int64 5
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler_params
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemtagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| value
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| itemid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| snmp_oid
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| hostid
: int64 4
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| name
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| key_
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| delay
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| history
: int64 8
: bytes
| '31d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trends
: int64 9
: bytes
| '365d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| value_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trapper_hosts
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| units
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| formula
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| logtimefmt
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| templateid
: int64 16
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| valuemapid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| params
: int64 18
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ipmi_sensor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| authtype
: int64 20
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| username
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| password
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| publickey
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| privatekey
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| flags
: int64 25
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| interfaceid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| inventory_link
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime
: int64 29
: bytes
| '7d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| evaltype
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| jmx_endpoint
: int64 31
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| master_itemid
: int64 32
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| timeout
: int64 33
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| url
: int64 34
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| query_fields
: int64 35
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| posts
: int64 36
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status_codes
: int64 37
: bytes
| '200'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| follow_redirects
: int64 38
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| post_type
: int64 39
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| http_proxy
: int64 40
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| headers
: int64 41
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| retrieve_mode
: int64 42
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| request_method
: int64 43
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| output_format
: int64 44
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_cert_file
: int64 45
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_file
: int64 46
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_password
: int64 47
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_peer
: int64 48
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_host
: int64 49
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| allow_traps
: int64 50
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| discover
: int64 51
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| uuid
: int64 52
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime_type
: int64 53
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime_type
: int64 54
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime
: int64 55
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenanceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenance_type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_since
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_till
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| tags_evaltype
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediaid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediatypeid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| sendto
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| active
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| severity
: int64 6
: bytes
| '63'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| period
: int64 7
: bytes
| '1-7,00:00-24:00'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userdirectory_mediaid
: int64 8
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| mediatypeid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_server
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_helo
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_email
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| exec_path
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| gsm_modem
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| username
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| passwd
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| status
: int64 11
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_port
: int64 12
: bytes
| '25'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_security
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_peer
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_host
: int64 15
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_authentication
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxsessions
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxattempts
: int64 18
: bytes
| '3'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| attempt_interval
: int64 19
: bytes
| '10s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| message_format
: int64 20
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| script
: int64 21
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| timeout
: int64 22
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| process_tags
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| show_event_menu
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_url
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_name
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| provider
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| operating_mode
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_connect
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_accept
: int64 6
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_issuer
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_subject
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk_identity
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| allowed_addresses
: int64 11
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| address
: int64 12
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| port
: int64 13
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| custom_timeouts
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_zabbix_agent
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_simple_check
: int64 16
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_snmp_agent
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_external_check
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_db_monitor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_http_agent
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_ssh_agent
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_telnet_agent
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_script
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_address
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_port
: int64 25
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxy_groupid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_browser
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| proxy_groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| description
: int64 3
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| failover_delay
: int64 4
: bytes
| '1m'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| min_online
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| lastaccess
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| version
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| compatibility
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| state
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| roleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| readonly
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| username
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| surname
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| passwd
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(60)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| url
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologin
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologout
: int64 8
: bytes
| '15m'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| lang
: int64 9
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(7)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| refresh
: int64 10
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| theme
: int64 11
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_failed
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_ip
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(39)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_clock
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| rows_per_page
: int64 15
: bytes
| '50'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| timezone
: int64 16
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(50)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| roleid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userdirectoryid
: int64 18
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| ts_provisioned
: int64 19
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| valuemapid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
> query
|
| 			SELECT
| 				tc.TABLE_NAME,
| 				cc.CONSTRAINT_NAME,
| 				cc.CHECK_CLAUSE,
| 				tc.ENFORCED
| 			FROM information_schema.CHECK_CONSTRAINTS cc
| 				JOIN information_schema.TABLE_CONSTRAINTS tc
| 					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
| 					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
| 			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
| 			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
| 		
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< column "ENFORCED" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "ENUM" "string"
< column "ACTION_TIMING" "ENUM" "string"
< column "ACTION_STATEMENT" "TEXT" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< row
: bytes
| connector_insert
: bytes
| connector
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,new.connectorid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_update
: bytes
| connector
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_delete
: bytes
| connector
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_insert
: bytes
| connector_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,new.connector_tagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_update
: bytes
| connector_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_delete
: bytes
| connector_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_insert
: bytes
| dchecks
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,new.dcheckid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_update
: bytes
| dchecks
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_delete
: bytes
| dchecks
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_insert
: bytes
| drules
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,new.druleid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_update
: bytes
| drules
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_delete
: bytes
| drules
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| set new.name_upper=upper(new.name)
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,new.hostid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| BEFORE
: bytes
| begin
| if new.name<>old.name
| then
| set new.name_upper=upper(new.name);
| end if;
| end
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_delete
: bytes
| hosts
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_insert
: bytes
| item_preproc
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,new.item_preprocid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_update
: bytes
| item_preproc
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_delete
: bytes
| item_preproc
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_insert
: bytes
| item_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,new.itemtagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_update
: bytes
| item_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_delete
: bytes
| item_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_insert
: bytes
| items
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,new.itemid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_update
: bytes
| items
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_delete
: bytes
| items
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_insert
: bytes
| proxy
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,new.proxyid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_update
: bytes
| proxy
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_delete
: bytes
| proxy
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_insert
: bytes
| proxy_group
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,new.proxy_groupid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_update
: bytes
| proxy_group
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_delete
: bytes
| proxy_group
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "ENUM" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
< column "DELETE_RULE" "ENUM" "string"
< column "UPDATE_RULE" "ENUM" "string"
< column "MATCH_OPTION" "ENUM" "string"
< row
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connector
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| drules
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenances
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| hstgrp
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_1
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_2
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemap
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_4
: bytes
| interface
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_5
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_1
: bytes
| users
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_2
: bytes
| media_type
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxy
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| users
: bytes
| c_users_1
: bytes
| role
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< row
: bytes
| entsdl_a5back_1
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connectorid
: bytes
| entsdl_a5back_1
: bytes
| connectorid
< row
: bytes
| entsdl_a5back_1
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| druleid
: bytes
| entsdl_a5back_1
: bytes
| druleid
< row
: bytes
| entsdl_a5back_1
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenanceid
: bytes
| entsdl_a5back_1
: bytes
| maintenanceid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| groupid
: bytes
| entsdl_a5back_1
: bytes
| groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_2
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemapid
: bytes
| entsdl_a5back_1
: bytes
| valuemapid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_4
: bytes
| interfaceid
: bytes
| entsdl_a5back_1
: bytes
| interfaceid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_5
: bytes
| master_itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_1
: bytes
| userid
: bytes
| entsdl_a5back_1
: bytes
| userid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_2
: bytes
| mediatypeid
: bytes
| entsdl_a5back_1
: bytes
| mediatypeid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| users
: bytes
| c_users_1
: bytes
| roleid
: bytes
| entsdl_a5back_1
: bytes
| roleid
< row
: bytes
| entsdl_a5back_1
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "VARCHAR"
< column "SUBPARTITION_EXPRESSION" "VARCHAR"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "TEXT" "string"
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| entsdl_a5back_1
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "ENUM" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "ENUM" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "VARCHAR" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| dchecks
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| drules
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| host_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 131072
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts_groups
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hstgrp
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| interface
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_preproc
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| items
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 114688
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| maintenances
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media_type
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_group
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| role
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| users
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| valuemap
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
|
| 		SELECT TABLESPACE_NAME
| 		FROM information_schema.FILES
| 		WHERE TABLESPACE_NAME >= CONCAT(?, '/') AND TABLESPACE_NAME < CONCAT(?, '0')
: string
| entsdl_a5back_1
: string
| entsdl_a5back_1
< result
< column "TABLESPACE_NAME" "VARCHAR" "string"
< row
: bytes
| entsdl_a5back_1/changelog
< row
: bytes
| entsdl_a5back_1/connector
< row
: bytes
| entsdl_a5back_1/connector_tag
< row
: bytes
| entsdl_a5back_1/dchecks
< row
: bytes
| entsdl_a5back_1/drules
< row
: bytes
| entsdl_a5back_1/host_rtdata
< row
: bytes
| entsdl_a5back_1/hosts
< row
: bytes
| entsdl_a5back_1/hosts_groups
< row
: bytes
| entsdl_a5back_1/hstgrp
< row
: bytes
| entsdl_a5back_1/interface
< row
: bytes
| entsdl_a5back_1/item_preproc
< row
: bytes
| entsdl_a5back_1/item_tag
< row
: bytes
| entsdl_a5back_1/items
< row
: bytes
| entsdl_a5back_1/maintenances
< row
: bytes
| entsdl_a5back_1/media
< row
: bytes
| entsdl_a5back_1/media_type
< row
: bytes
| entsdl_a5back_1/proxy
< row
: bytes
| entsdl_a5back_1/proxy_group
< row
: bytes
| entsdl_a5back_1/proxy_rtdata
< row
: bytes
| entsdl_a5back_1/role
< row
: bytes
| entsdl_a5back_1/users
< row
: bytes
| entsdl_a5back_1/valuemap
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| entsdl_a5back_1
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSDLEnterpriseApplyBack default#3
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.0.46
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				INDEX_NAME,
| 				COLUMN_NAME,
| 				COLLATION,
| 				IFNULL(SUB_PART, -1),
| 				EXPRESSION,
| 				SEQ_IN_INDEX,
| 				INDEX_TYPE,
| 				NON_UNIQUE,
| 				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
| 				INDEX_COMMENT
| 			FROM information_schema.STATISTICS
| 			WHERE TABLE_SCHEMA = ?
| 			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "EXPRESSION" "TEXT"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "INT" "int32"
< column "CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END" "INT" "int32"
< column "INDEX_COMMENT" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| changelog_1
: bytes
| clock
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| changelog
: bytes
| PRIMARY
: bytes
| changelogid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| connector_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| PRIMARY
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| connector_tag_1
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| PRIMARY
: bytes
| connector_tagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| host_source
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| name_source
: bytes
| A
: int64 -1
: null
: int64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| PRIMARY
: bytes
| dcheckid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_1
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| PRIMARY
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| host_rtdata
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_1
: bytes
| host
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_2
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_3
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_4
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_5
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_6
: bytes
| name_upper
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_7
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_8
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_2
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| PRIMARY
: bytes
| hostgroupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| PRIMARY
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| ip
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| dns
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_3
: bytes
| available
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| PRIMARY
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| step
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| PRIMARY
: bytes
| item_preprocid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| item_tag_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| PRIMARY
: bytes
| itemtagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| key_
: bytes
| A
: int64 764
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_3
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_4
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_5
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_6
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_7
: bytes
| master_itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_8
: bytes
| key_
: bytes
| A
: int64 768
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| PRIMARY
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_since
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_till
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| PRIMARY
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_1
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_2
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_3
: bytes
| userdirectory_mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| PRIMARY
: bytes
| mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| media_type_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| PRIMARY
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_2
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| proxy_group
: bytes
| PRIMARY
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy_rtdata
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| PRIMARY
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| role_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| PRIMARY
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_1
: bytes
| username
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_2
: bytes
| userdirectoryid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_3
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| PRIMARY
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA,
| 			SRS_ID
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED INT" "uint32"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "TEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "TEXT" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "BLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< column "SRS_ID" "UNSIGNED INT"
< row
: bytes
| changelog
: bytes
| changelogid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| auto_increment
: null
< row
: bytes
| changelog
: bytes
| object
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| objectid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| operation
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| clock
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| connectorid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| protocol
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| data_type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| url
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_records
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_senders
: int64 7
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_attempts
: int64 8
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| timeout
: int64 9
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| http_proxy
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| authtype
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| username
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| password
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| token
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_peer
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_host
: int64 16
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_cert_file
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_file
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_password
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| description
: int64 20
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| status
: int64 21
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| tags_evaltype
: int64 22
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| item_value_type
: int64 23
: bytes
| '31'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| attempt_interval
: int64 24
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connector_tagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connectorid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| operator
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| value
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| dcheckid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| druleid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| key_
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmp_community
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| ports
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securityname
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securitylevel
: int64 8
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authpassphrase
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privpassphrase
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| uniq
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authprotocol
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privprotocol
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_contextname
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| host_source
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| name_source
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| allow_redirect
: int64 17
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| druleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| iprange
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| delay
: int64 5
: bytes
| '1h'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| status
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| concurrency_max
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| error
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| active_available
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| host
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| status
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_authtype
: int64 5
: bytes
| '-1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_privilege
: int64 6
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_username
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(16)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_password
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenanceid
: int64 9
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_from
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| flags
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| templateid
: int64 15
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| description
: int64 16
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_connect
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_accept
: int64 18
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_issuer
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_subject
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk_identity
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| discover
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| custom_interfaces
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| uuid
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name_upper
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_name
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_version
: int64 28
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxy_groupid
: int64 29
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| monitored_by
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostgroupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| groupid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| flags
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| type
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| interfaceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| main
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| type
: int64 4
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| useip
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| ip
: int64 6
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| dns
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| port
: int64 8
: bytes
| '10050'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| available
: int64 9
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| error
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| errors_from
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| disable_until
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| item_preprocid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| step
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| params
: int64 5
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler_params
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemtagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| value
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| itemid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| snmp_oid
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| hostid
: int64 4
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| name
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| key_
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| delay
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| history
: int64 8
: bytes
| '31d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trends
: int64 9
: bytes
| '365d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| value_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trapper_hosts
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| units
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| formula
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| logtimefmt
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| templateid
: int64 16
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| valuemapid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| params
: int64 18
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ipmi_sensor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| authtype
: int64 20
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| username
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| password
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| publickey
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| privatekey
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| flags
: int64 25
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| interfaceid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| inventory_link
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime
: int64 29
: bytes
| '7d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| evaltype
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| jmx_endpoint
: int64 31
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| master_itemid
: int64 32
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| timeout
: int64 33
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| url
: int64 34
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| query_fields
: int64 35
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| posts
: int64 36
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status_codes
: int64 37
: bytes
| '200'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| follow_redirects
: int64 38
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| post_type
: int64 39
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| http_proxy
: int64 40
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| headers
: int64 41
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| retrieve_mode
: int64 42
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| request_method
: int64 43
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| output_format
: int64 44
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_cert_file
: int64 45
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_file
: int64 46
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_password
: int64 47
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_peer
: int64 48
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_host
: int64 49
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| allow_traps
: int64 50
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| discover
: int64 51
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| uuid
: int64 52
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime_type
: int64 53
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime_type
: int64 54
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime
: int64 55
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenanceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenance_type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_since
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_till
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| tags_evaltype
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediaid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediatypeid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| sendto
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| active
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| severity
: int64 6
: bytes
| '63'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| period
: int64 7
: bytes
| '1-7,00:00-24:00'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userdirectory_mediaid
: int64 8
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| mediatypeid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_server
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_helo
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_email
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| exec_path
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| gsm_modem
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| username
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| passwd
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| status
: int64 11
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_port
: int64 12
: bytes
| '25'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_security
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_peer
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_host
: int64 15
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_authentication
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxsessions
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxattempts
: int64 18
: bytes
| '3'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| attempt_interval
: int64 19
: bytes
| '10s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| message_format
: int64 20
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| script
: int64 21
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| timeout
: int64 22
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| process_tags
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| show_event_menu
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_url
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_name
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| provider
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| operating_mode
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_connect
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_accept
: int64 6
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_issuer
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_subject
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk_identity
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| allowed_addresses
: int64 11
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| address
: int64 12
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| port
: int64 13
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| custom_timeouts
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_zabbix_agent
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_simple_check
: int64 16
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_snmp_agent
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_external_check
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_db_monitor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_http_agent
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_ssh_agent
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_telnet_agent
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_script
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_address
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_port
: int64 25
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxy_groupid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_browser
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| proxy_groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| description
: int64 3
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| failover_delay
: int64 4
: bytes
| '1m'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| min_online
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| lastaccess
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| version
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| compatibility
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| state
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| roleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| readonly
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| username
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| surname
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| passwd
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(60)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| url
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologin
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologout
: int64 8
: bytes
| '15m'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| lang
: int64 9
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(7)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| refresh
: int64 10
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| theme
: int64 11
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_failed
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_ip
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(39)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_clock
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| rows_per_page
: int64 15
: bytes
| '50'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| timezone
: int64 16
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(50)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| roleid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userdirectoryid
: int64 18
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| ts_provisioned
: int64 19
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| valuemapid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
> query
|
| 			SELECT
| 				tc.TABLE_NAME,
| 				cc.CONSTRAINT_NAME,
| 				cc.CHECK_CLAUSE,
| 				tc.ENFORCED
| 			FROM information_schema.CHECK_CONSTRAINTS cc
| 				JOIN information_schema.TABLE_CONSTRAINTS tc
| 					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
| 					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
| 			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
| 			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
| 		
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< column "ENFORCED" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "ENUM" "string"
< column "ACTION_TIMING" "ENUM" "string"
< column "ACTION_STATEMENT" "TEXT" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< row
: bytes
| connector_insert
: bytes
| connector
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,new.connectorid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_update
: bytes
| connector
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_delete
: bytes
| connector
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_insert
: bytes
| connector_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,new.connector_tagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_update
: bytes
| connector_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_delete
: bytes
| connector_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_insert
: bytes
| dchecks
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,new.dcheckid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_update
: bytes
| dchecks
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_delete
: bytes
| dchecks
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_insert
: bytes
| drules
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,new.druleid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_update
: bytes
| drules
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_delete
: bytes
| drules
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| set new.name_upper=upper(new.name)
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,new.hostid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| BEFORE
: bytes
| begin
| if new.name<>old.name
| then
| set new.name_upper=upper(new.name);
| end if;
| end
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_delete
: bytes
| hosts
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_insert
: bytes
| item_preproc
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,new.item_preprocid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_update
: bytes
| item_preproc
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_delete
: bytes
| item_preproc
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_insert
: bytes
| item_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,new.itemtagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_update
: bytes
| item_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_delete
: bytes
| item_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_insert
: bytes
| items
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,new.itemid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_update
: bytes
| items
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_delete
: bytes
| items
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_insert
: bytes
| proxy
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,new.proxyid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_update
: bytes
| proxy
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_delete
: bytes
| proxy
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_insert
: bytes
| proxy_group
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,new.proxy_groupid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_update
: bytes
| proxy_group
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_delete
: bytes
| proxy_group
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "ENUM" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
< column "DELETE_RULE" "ENUM" "string"
< column "UPDATE_RULE" "ENUM" "string"
< column "MATCH_OPTION" "ENUM" "string"
< row
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connector
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| drules
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenances
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| hstgrp
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_1
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_2
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemap
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_4
: bytes
| interface
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_5
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_1
: bytes
| users
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_2
: bytes
| media_type
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxy
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| users
: bytes
| c_users_1
: bytes
| role
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< row
: bytes
| entsdl_a5back_1
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connectorid
: bytes
| entsdl_a5back_1
: bytes
| connectorid
< row
: bytes
| entsdl_a5back_1
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| druleid
: bytes
| entsdl_a5back_1
: bytes
| druleid
< row
: bytes
| entsdl_a5back_1
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenanceid
: bytes
| entsdl_a5back_1
: bytes
| maintenanceid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| groupid
: bytes
| entsdl_a5back_1
: bytes
| groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_2
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemapid
: bytes
| entsdl_a5back_1
: bytes
| valuemapid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_4
: bytes
| interfaceid
: bytes
| entsdl_a5back_1
: bytes
| interfaceid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_5
: bytes
| master_itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_1
: bytes
| userid
: bytes
| entsdl_a5back_1
: bytes
| userid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_2
: bytes
| mediatypeid
: bytes
| entsdl_a5back_1
: bytes
| mediatypeid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| users
: bytes
| c_users_1
: bytes
| roleid
: bytes
| entsdl_a5back_1
: bytes
| roleid
< row
: bytes
| entsdl_a5back_1
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "VARCHAR"
< column "SUBPARTITION_EXPRESSION" "VARCHAR"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "TEXT" "string"
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| entsdl_a5back_1
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "ENUM" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "ENUM" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "VARCHAR" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| dchecks
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| drules
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| host_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 131072
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts_groups
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hstgrp
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| interface
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_preproc
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| items
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 114688
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| maintenances
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media_type
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_group
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| role
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| users
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| valuemap
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
|
| 		SELECT TABLESPACE_NAME
| 		FROM information_schema.FILES
| 		WHERE TABLESPACE_NAME >= CONCAT(?, '/') AND TABLESPACE_NAME < CONCAT(?, '0')
: string
| entsdl_a5back_1
: string
| entsdl_a5back_1
< result
< column "TABLESPACE_NAME" "VARCHAR" "string"
< row
: bytes
| entsdl_a5back_1/changelog
< row
: bytes
| entsdl_a5back_1/connector
< row
: bytes
| entsdl_a5back_1/connector_tag
< row
: bytes
| entsdl_a5back_1/dchecks
< row
: bytes
| entsdl_a5back_1/drules
< row
: bytes
| entsdl_a5back_1/host_rtdata
< row
: bytes
| entsdl_a5back_1/hosts
< row
: bytes
| entsdl_a5back_1/hosts_groups
< row
: bytes
| entsdl_a5back_1/hstgrp
< row
: bytes
| entsdl_a5back_1/interface
< row
: bytes
| entsdl_a5back_1/item_preproc
< row
: bytes
| entsdl_a5back_1/item_tag
< row
: bytes
| entsdl_a5back_1/items
< row
: bytes
| entsdl_a5back_1/maintenances
< row
: bytes
| entsdl_a5back_1/media
< row
: bytes
| entsdl_a5back_1/media_type
< row
: bytes
| entsdl_a5back_1/proxy
< row
: bytes
| entsdl_a5back_1/proxy_group
< row
: bytes
| entsdl_a5back_1/proxy_rtdata
< row
: bytes
| entsdl_a5back_1/role
< row
: bytes
| entsdl_a5back_1/users
< row
: bytes
| entsdl_a5back_1/valuemap
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| entsdl_a5back_1
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSDLEnterpriseApplyBack default#4
> begin
< ok
> exec
| ALTER TABLE `users` DROP INDEX `users_2`;
< ok 0 0
> exec
|
| ALTER TABLE `users` DROP COLUMN `attempt_ip`;
< ok 0 0
> exec
|
| CREATE TABLE `ent_ab_t` (
|   `id` bigint unsigned NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
< ok 0 0
> exec
|
| ALTER TABLE `media_type` MODIFY COLUMN `smtp_helo` varchar(300) NOT NULL DEFAULT ''
< ok 0 0
> commit
< ok

== TestSDLEnterpriseApplyBack default#5
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.0.46
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				INDEX_NAME,
| 				COLUMN_NAME,
| 				COLLATION,
| 				IFNULL(SUB_PART, -1),
| 				EXPRESSION,
| 				SEQ_IN_INDEX,
| 				INDEX_TYPE,
| 				NON_UNIQUE,
| 				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
| 				INDEX_COMMENT
| 			FROM information_schema.STATISTICS
| 			WHERE TABLE_SCHEMA = ?
| 			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "EXPRESSION" "TEXT"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "INT" "int32"
< column "CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END" "INT" "int32"
< column "INDEX_COMMENT" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| changelog_1
: bytes
| clock
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| changelog
: bytes
| PRIMARY
: bytes
| changelogid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| connector_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| PRIMARY
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| connector_tag_1
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| PRIMARY
: bytes
| connector_tagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| host_source
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| name_source
: bytes
| A
: int64 -1
: null
: int64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| PRIMARY
: bytes
| dcheckid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_1
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| PRIMARY
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| ent_ab_t
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| host_rtdata
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_1
: bytes
| host
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_2
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_3
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_4
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_5
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_6
: bytes
| name_upper
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_7
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_8
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_2
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| PRIMARY
: bytes
| hostgroupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| PRIMARY
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| ip
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| dns
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_3
: bytes
| available
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| PRIMARY
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| step
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| PRIMARY
: bytes
| item_preprocid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| item_tag_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| PRIMARY
: bytes
| itemtagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| key_
: bytes
| A
: int64 764
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_3
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_4
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_5
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_6
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_7
: bytes
| master_itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_8
: bytes
| key_
: bytes
| A
: int64 768
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| PRIMARY
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_since
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_till
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| PRIMARY
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_1
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_2
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_3
: bytes
| userdirectory_mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| PRIMARY
: bytes
| mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| media_type_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| PRIMARY
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_2
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| proxy_group
: bytes
| PRIMARY
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy_rtdata
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| PRIMARY
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| role_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| PRIMARY
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_1
: bytes
| username
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_3
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| PRIMARY
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA,
| 			SRS_ID
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED INT" "uint32"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "TEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "TEXT" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "BLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< column "SRS_ID" "UNSIGNED INT"
< row
: bytes
| changelog
: bytes
| changelogid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| auto_increment
: null
< row
: bytes
| changelog
: bytes
| object
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| objectid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| operation
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| clock
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| connectorid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| protocol
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| data_type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| url
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_records
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_senders
: int64 7
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_attempts
: int64 8
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| timeout
: int64 9
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| http_proxy
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| authtype
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| username
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| password
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| token
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_peer
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_host
: int64 16
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_cert_file
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_file
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_password
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| description
: int64 20
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| status
: int64 21
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| tags_evaltype
: int64 22
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| item_value_type
: int64 23
: bytes
| '31'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| attempt_interval
: int64 24
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connector_tagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connectorid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| operator
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| value
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| dcheckid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| druleid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| key_
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmp_community
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| ports
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securityname
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securitylevel
: int64 8
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authpassphrase
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privpassphrase
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| uniq
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authprotocol
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privprotocol
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_contextname
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| host_source
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| name_source
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| allow_redirect
: int64 17
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| druleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| iprange
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| delay
: int64 5
: bytes
| '1h'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| status
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| concurrency_max
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| error
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| ent_ab_t
: bytes
| id
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| active_available
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| host
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| status
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_authtype
: int64 5
: bytes
| '-1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_privilege
: int64 6
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_username
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(16)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_password
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenanceid
: int64 9
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_from
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| flags
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| templateid
: int64 15
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| description
: int64 16
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_connect
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_accept
: int64 18
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_issuer
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_subject
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk_identity
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| discover
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| custom_interfaces
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| uuid
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name_upper
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_name
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_version
: int64 28
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxy_groupid
: int64 29
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| monitored_by
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostgroupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| groupid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| flags
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| type
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| interfaceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| main
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| type
: int64 4
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| useip
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| ip
: int64 6
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| dns
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| port
: int64 8
: bytes
| '10050'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| available
: int64 9
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| error
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| errors_from
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| disable_until
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| item_preprocid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| step
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| params
: int64 5
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler_params
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemtagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| value
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| itemid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| snmp_oid
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| hostid
: int64 4
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| name
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| key_
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| delay
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| history
: int64 8
: bytes
| '31d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trends
: int64 9
: bytes
| '365d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| value_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trapper_hosts
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| units
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| formula
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| logtimefmt
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| templateid
: int64 16
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| valuemapid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| params
: int64 18
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ipmi_sensor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| authtype
: int64 20
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| username
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| password
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| publickey
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| privatekey
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| flags
: int64 25
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| interfaceid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| inventory_link
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime
: int64 29
: bytes
| '7d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| evaltype
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| jmx_endpoint
: int64 31
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| master_itemid
: int64 32
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| timeout
: int64 33
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| url
: int64 34
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| query_fields
: int64 35
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| posts
: int64 36
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status_codes
: int64 37
: bytes
| '200'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| follow_redirects
: int64 38
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| post_type
: int64 39
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| http_proxy
: int64 40
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| headers
: int64 41
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| retrieve_mode
: int64 42
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| request_method
: int64 43
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| output_format
: int64 44
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_cert_file
: int64 45
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_file
: int64 46
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_password
: int64 47
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_peer
: int64 48
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_host
: int64 49
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| allow_traps
: int64 50
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| discover
: int64 51
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| uuid
: int64 52
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime_type
: int64 53
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime_type
: int64 54
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime
: int64 55
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenanceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenance_type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_since
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_till
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| tags_evaltype
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediaid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediatypeid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| sendto
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| active
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| severity
: int64 6
: bytes
| '63'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| period
: int64 7
: bytes
| '1-7,00:00-24:00'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userdirectory_mediaid
: int64 8
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| mediatypeid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_server
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_helo
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(300)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_email
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| exec_path
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| gsm_modem
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| username
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| passwd
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| status
: int64 11
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_port
: int64 12
: bytes
| '25'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_security
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_peer
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_host
: int64 15
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_authentication
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxsessions
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxattempts
: int64 18
: bytes
| '3'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| attempt_interval
: int64 19
: bytes
| '10s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| message_format
: int64 20
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| script
: int64 21
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| timeout
: int64 22
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| process_tags
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| show_event_menu
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_url
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_name
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| provider
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| operating_mode
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_connect
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_accept
: int64 6
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_issuer
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_subject
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk_identity
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| allowed_addresses
: int64 11
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| address
: int64 12
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| port
: int64 13
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| custom_timeouts
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_zabbix_agent
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_simple_check
: int64 16
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_snmp_agent
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_external_check
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_db_monitor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_http_agent
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_ssh_agent
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_telnet_agent
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_script
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_address
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_port
: int64 25
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxy_groupid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_browser
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| proxy_groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| description
: int64 3
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| failover_delay
: int64 4
: bytes
| '1m'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| min_online
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| lastaccess
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| version
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| compatibility
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| state
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| roleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| readonly
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| username
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| surname
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| passwd
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(60)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| url
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologin
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologout
: int64 8
: bytes
| '15m'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| lang
: int64 9
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(7)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| refresh
: int64 10
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| theme
: int64 11
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_failed
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_clock
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| rows_per_page
: int64 14
: bytes
| '50'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| timezone
: int64 15
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(50)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| roleid
: int64 16
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userdirectoryid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| ts_provisioned
: int64 18
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| valuemapid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
> query
|
| 			SELECT
| 				tc.TABLE_NAME,
| 				cc.CONSTRAINT_NAME,
| 				cc.CHECK_CLAUSE,
| 				tc.ENFORCED
| 			FROM information_schema.CHECK_CONSTRAINTS cc
| 				JOIN information_schema.TABLE_CONSTRAINTS tc
| 					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
| 					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
| 			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
| 			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
| 		
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< column "ENFORCED" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "ENUM" "string"
< column "ACTION_TIMING" "ENUM" "string"
< column "ACTION_STATEMENT" "TEXT" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< row
: bytes
| connector_insert
: bytes
| connector
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,new.connectorid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_update
: bytes
| connector
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_delete
: bytes
| connector
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_insert
: bytes
| connector_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,new.connector_tagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_update
: bytes
| connector_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_delete
: bytes
| connector_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_insert
: bytes
| dchecks
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,new.dcheckid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_update
: bytes
| dchecks
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_delete
: bytes
| dchecks
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_insert
: bytes
| drules
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,new.druleid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_update
: bytes
| drules
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_delete
: bytes
| drules
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| set new.name_upper=upper(new.name)
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,new.hostid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| BEFORE
: bytes
| begin
| if new.name<>old.name
| then
| set new.name_upper=upper(new.name);
| end if;
| end
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_delete
: bytes
| hosts
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_insert
: bytes
| item_preproc
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,new.item_preprocid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_update
: bytes
| item_preproc
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_delete
: bytes
| item_preproc
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_insert
: bytes
| item_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,new.itemtagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_update
: bytes
| item_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_delete
: bytes
| item_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_insert
: bytes
| items
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,new.itemid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_update
: bytes
| items
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_delete
: bytes
| items
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_insert
: bytes
| proxy
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,new.proxyid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_update
: bytes
| proxy
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_delete
: bytes
| proxy
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_insert
: bytes
| proxy_group
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,new.proxy_groupid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_update
: bytes
| proxy_group
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_delete
: bytes
| proxy_group
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "ENUM" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
< column "DELETE_RULE" "ENUM" "string"
< column "UPDATE_RULE" "ENUM" "string"
< column "MATCH_OPTION" "ENUM" "string"
< row
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connector
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| drules
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenances
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| hstgrp
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_1
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_2
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemap
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_4
: bytes
| interface
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_5
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_1
: bytes
| users
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_2
: bytes
| media_type
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxy
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| users
: bytes
| c_users_1
: bytes
| role
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< row
: bytes
| entsdl_a5back_1
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connectorid
: bytes
| entsdl_a5back_1
: bytes
| connectorid
< row
: bytes
| entsdl_a5back_1
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| druleid
: bytes
| entsdl_a5back_1
: bytes
| druleid
< row
: bytes
| entsdl_a5back_1
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenanceid
: bytes
| entsdl_a5back_1
: bytes
| maintenanceid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| groupid
: bytes
| entsdl_a5back_1
: bytes
| groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_2
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemapid
: bytes
| entsdl_a5back_1
: bytes
| valuemapid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_4
: bytes
| interfaceid
: bytes
| entsdl_a5back_1
: bytes
| interfaceid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_5
: bytes
| master_itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_1
: bytes
| userid
: bytes
| entsdl_a5back_1
: bytes
| userid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_2
: bytes
| mediatypeid
: bytes
| entsdl_a5back_1
: bytes
| mediatypeid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| users
: bytes
| c_users_1
: bytes
| roleid
: bytes
| entsdl_a5back_1
: bytes
| roleid
< row
: bytes
| entsdl_a5back_1
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "VARCHAR"
< column "SUBPARTITION_EXPRESSION" "VARCHAR"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "TEXT" "string"
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| entsdl_a5back_1
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "ENUM" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "ENUM" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "VARCHAR" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| dchecks
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| drules
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| ent_ab_t
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| host_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 131072
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts_groups
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hstgrp
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| interface
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_preproc
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| items
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 114688
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| maintenances
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media_type
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_group
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| role
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| users
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| valuemap
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
|
| 		SELECT TABLESPACE_NAME
| 		FROM information_schema.FILES
| 		WHERE TABLESPACE_NAME >= CONCAT(?, '/') AND TABLESPACE_NAME < CONCAT(?, '0')
: string
| entsdl_a5back_1
: string
| entsdl_a5back_1
< result
< column "TABLESPACE_NAME" "VARCHAR" "string"
< row
: bytes
| entsdl_a5back_1/changelog
< row
: bytes
| entsdl_a5back_1/connector
< row
: bytes
| entsdl_a5back_1/connector_tag
< row
: bytes
| entsdl_a5back_1/dchecks
< row
: bytes
| entsdl_a5back_1/drules
< row
: bytes
| entsdl_a5back_1/ent_ab_t
< row
: bytes
| entsdl_a5back_1/host_rtdata
< row
: bytes
| entsdl_a5back_1/hosts
< row
: bytes
| entsdl_a5back_1/hosts_groups
< row
: bytes
| entsdl_a5back_1/hstgrp
< row
: bytes
| entsdl_a5back_1/interface
< row
: bytes
| entsdl_a5back_1/item_preproc
< row
: bytes
| entsdl_a5back_1/item_tag
< row
: bytes
| entsdl_a5back_1/items
< row
: bytes
| entsdl_a5back_1/maintenances
< row
: bytes
| entsdl_a5back_1/media
< row
: bytes
| entsdl_a5back_1/media_type
< row
: bytes
| entsdl_a5back_1/proxy
< row
: bytes
| entsdl_a5back_1/proxy_group
< row
: bytes
| entsdl_a5back_1/proxy_rtdata
< row
: bytes
| entsdl_a5back_1/role
< row
: bytes
| entsdl_a5back_1/users
< row
: bytes
| entsdl_a5back_1/valuemap
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| entsdl_a5back_1
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSDLEnterpriseApplyBack default#6
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.0.46
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				INDEX_NAME,
| 				COLUMN_NAME,
| 				COLLATION,
| 				IFNULL(SUB_PART, -1),
| 				EXPRESSION,
| 				SEQ_IN_INDEX,
| 				INDEX_TYPE,
| 				NON_UNIQUE,
| 				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
| 				INDEX_COMMENT
| 			FROM information_schema.STATISTICS
| 			WHERE TABLE_SCHEMA = ?
| 			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "EXPRESSION" "TEXT"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "INT" "int32"
< column "CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END" "INT" "int32"
< column "INDEX_COMMENT" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| changelog_1
: bytes
| clock
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| changelog
: bytes
| PRIMARY
: bytes
| changelogid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| connector_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| PRIMARY
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| connector_tag_1
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| PRIMARY
: bytes
| connector_tagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| host_source
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| name_source
: bytes
| A
: int64 -1
: null
: int64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| PRIMARY
: bytes
| dcheckid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_1
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| PRIMARY
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| ent_ab_t
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| host_rtdata
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_1
: bytes
| host
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_2
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_3
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_4
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_5
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_6
: bytes
| name_upper
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_7
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_8
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_2
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| PRIMARY
: bytes
| hostgroupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| PRIMARY
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| ip
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| dns
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_3
: bytes
| available
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| PRIMARY
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| step
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| PRIMARY
: bytes
| item_preprocid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| item_tag_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| PRIMARY
: bytes
| itemtagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| key_
: bytes
| A
: int64 764
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_3
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_4
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_5
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_6
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_7
: bytes
| master_itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_8
: bytes
| key_
: bytes
| A
: int64 768
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| PRIMARY
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_since
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_till
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| PRIMARY
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_1
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_2
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_3
: bytes
| userdirectory_mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| PRIMARY
: bytes
| mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| media_type_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| PRIMARY
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_2
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| proxy_group
: bytes
| PRIMARY
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy_rtdata
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| PRIMARY
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| role_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| PRIMARY
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_1
: bytes
| username
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_3
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| PRIMARY
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA,
| 			SRS_ID
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED INT" "uint32"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "TEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "TEXT" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "BLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< column "SRS_ID" "UNSIGNED INT"
< row
: bytes
| changelog
: bytes
| changelogid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| auto_increment
: null
< row
: bytes
| changelog
: bytes
| object
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| objectid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| operation
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| clock
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| connectorid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| protocol
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| data_type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| url
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_records
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_senders
: int64 7
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_attempts
: int64 8
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| timeout
: int64 9
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| http_proxy
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| authtype
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| username
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| password
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| token
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_peer
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_host
: int64 16
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_cert_file
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_file
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_password
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| description
: int64 20
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| status
: int64 21
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| tags_evaltype
: int64 22
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| item_value_type
: int64 23
: bytes
| '31'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| attempt_interval
: int64 24
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connector_tagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connectorid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| operator
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| value
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| dcheckid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| druleid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| key_
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmp_community
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| ports
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securityname
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securitylevel
: int64 8
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authpassphrase
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privpassphrase
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| uniq
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authprotocol
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privprotocol
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_contextname
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| host_source
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| name_source
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| allow_redirect
: int64 17
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| druleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| iprange
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| delay
: int64 5
: bytes
| '1h'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| status
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| concurrency_max
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| error
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| ent_ab_t
: bytes
| id
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| active_available
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| host
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| status
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_authtype
: int64 5
: bytes
| '-1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_privilege
: int64 6
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_username
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(16)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_password
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenanceid
: int64 9
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_from
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| flags
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| templateid
: int64 15
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| description
: int64 16
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_connect
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_accept
: int64 18
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_issuer
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_subject
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk_identity
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| discover
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| custom_interfaces
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| uuid
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name_upper
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_name
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_version
: int64 28
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxy_groupid
: int64 29
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| monitored_by
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostgroupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| groupid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| flags
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| type
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| interfaceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| main
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| type
: int64 4
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| useip
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| ip
: int64 6
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| dns
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| port
: int64 8
: bytes
| '10050'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| available
: int64 9
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| error
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| errors_from
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| disable_until
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| item_preprocid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| step
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| params
: int64 5
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler_params
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemtagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| value
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| itemid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| snmp_oid
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| hostid
: int64 4
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| name
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| key_
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| delay
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| history
: int64 8
: bytes
| '31d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trends
: int64 9
: bytes
| '365d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| value_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trapper_hosts
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| units
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| formula
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| logtimefmt
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| templateid
: int64 16
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| valuemapid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| params
: int64 18
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ipmi_sensor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| authtype
: int64 20
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| username
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| password
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| publickey
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| privatekey
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| flags
: int64 25
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| interfaceid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| inventory_link
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime
: int64 29
: bytes
| '7d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| evaltype
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| jmx_endpoint
: int64 31
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| master_itemid
: int64 32
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| timeout
: int64 33
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| url
: int64 34
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| query_fields
: int64 35
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| posts
: int64 36
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status_codes
: int64 37
: bytes
| '200'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| follow_redirects
: int64 38
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| post_type
: int64 39
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| http_proxy
: int64 40
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| headers
: int64 41
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| retrieve_mode
: int64 42
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| request_method
: int64 43
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| output_format
: int64 44
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_cert_file
: int64 45
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_file
: int64 46
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_password
: int64 47
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_peer
: int64 48
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_host
: int64 49
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| allow_traps
: int64 50
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| discover
: int64 51
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| uuid
: int64 52
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime_type
: int64 53
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime_type
: int64 54
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime
: int64 55
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenanceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenance_type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_since
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_till
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| tags_evaltype
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediaid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediatypeid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| sendto
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| active
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| severity
: int64 6
: bytes
| '63'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| period
: int64 7
: bytes
| '1-7,00:00-24:00'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userdirectory_mediaid
: int64 8
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| mediatypeid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_server
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_helo
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(300)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_email
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| exec_path
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| gsm_modem
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| username
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| passwd
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| status
: int64 11
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_port
: int64 12
: bytes
| '25'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_security
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_peer
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_host
: int64 15
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_authentication
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxsessions
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxattempts
: int64 18
: bytes
| '3'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| attempt_interval
: int64 19
: bytes
| '10s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| message_format
: int64 20
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| script
: int64 21
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| timeout
: int64 22
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| process_tags
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| show_event_menu
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_url
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_name
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| provider
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| operating_mode
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_connect
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_accept
: int64 6
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_issuer
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_subject
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk_identity
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| allowed_addresses
: int64 11
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| address
: int64 12
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| port
: int64 13
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| custom_timeouts
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_zabbix_agent
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_simple_check
: int64 16
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_snmp_agent
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_external_check
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_db_monitor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_http_agent
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_ssh_agent
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_telnet_agent
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_script
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_address
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_port
: int64 25
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxy_groupid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_browser
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| proxy_groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| description
: int64 3
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| failover_delay
: int64 4
: bytes
| '1m'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| min_online
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| lastaccess
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| version
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| compatibility
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| state
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| roleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| readonly
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| username
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| surname
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| passwd
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(60)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| url
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologin
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologout
: int64 8
: bytes
| '15m'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| lang
: int64 9
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(7)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| refresh
: int64 10
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| theme
: int64 11
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_failed
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_clock
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| rows_per_page
: int64 14
: bytes
| '50'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| timezone
: int64 15
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(50)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| roleid
: int64 16
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userdirectoryid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| ts_provisioned
: int64 18
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| valuemapid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
> query
|
| 			SELECT
| 				tc.TABLE_NAME,
| 				cc.CONSTRAINT_NAME,
| 				cc.CHECK_CLAUSE,
| 				tc.ENFORCED
| 			FROM information_schema.CHECK_CONSTRAINTS cc
| 				JOIN information_schema.TABLE_CONSTRAINTS tc
| 					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
| 					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
| 			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
| 			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
| 		
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< column "ENFORCED" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "ENUM" "string"
< column "ACTION_TIMING" "ENUM" "string"
< column "ACTION_STATEMENT" "TEXT" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< row
: bytes
| connector_insert
: bytes
| connector
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,new.connectorid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_update
: bytes
| connector
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_delete
: bytes
| connector
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_insert
: bytes
| connector_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,new.connector_tagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_update
: bytes
| connector_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_delete
: bytes
| connector_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_insert
: bytes
| dchecks
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,new.dcheckid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_update
: bytes
| dchecks
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_delete
: bytes
| dchecks
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_insert
: bytes
| drules
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,new.druleid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_update
: bytes
| drules
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_delete
: bytes
| drules
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| set new.name_upper=upper(new.name)
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,new.hostid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| BEFORE
: bytes
| begin
| if new.name<>old.name
| then
| set new.name_upper=upper(new.name);
| end if;
| end
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_delete
: bytes
| hosts
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_insert
: bytes
| item_preproc
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,new.item_preprocid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_update
: bytes
| item_preproc
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_delete
: bytes
| item_preproc
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_insert
: bytes
| item_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,new.itemtagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_update
: bytes
| item_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_delete
: bytes
| item_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_insert
: bytes
| items
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,new.itemid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_update
: bytes
| items
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_delete
: bytes
| items
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_insert
: bytes
| proxy
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,new.proxyid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_update
: bytes
| proxy
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_delete
: bytes
| proxy
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_insert
: bytes
| proxy_group
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,new.proxy_groupid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_update
: bytes
| proxy_group
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_delete
: bytes
| proxy_group
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "ENUM" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
< column "DELETE_RULE" "ENUM" "string"
< column "UPDATE_RULE" "ENUM" "string"
< column "MATCH_OPTION" "ENUM" "string"
< row
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connector
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| drules
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenances
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| hstgrp
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_1
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_2
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemap
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_4
: bytes
| interface
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_5
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_1
: bytes
| users
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_2
: bytes
| media_type
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxy
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| users
: bytes
| c_users_1
: bytes
| role
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< row
: bytes
| entsdl_a5back_1
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connectorid
: bytes
| entsdl_a5back_1
: bytes
| connectorid
< row
: bytes
| entsdl_a5back_1
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| druleid
: bytes
| entsdl_a5back_1
: bytes
| druleid
< row
: bytes
| entsdl_a5back_1
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenanceid
: bytes
| entsdl_a5back_1
: bytes
| maintenanceid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| groupid
: bytes
| entsdl_a5back_1
: bytes
| groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_2
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemapid
: bytes
| entsdl_a5back_1
: bytes
| valuemapid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_4
: bytes
| interfaceid
: bytes
| entsdl_a5back_1
: bytes
| interfaceid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_5
: bytes
| master_itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_1
: bytes
| userid
: bytes
| entsdl_a5back_1
: bytes
| userid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_2
: bytes
| mediatypeid
: bytes
| entsdl_a5back_1
: bytes
| mediatypeid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| users
: bytes
| c_users_1
: bytes
| roleid
: bytes
| entsdl_a5back_1
: bytes
| roleid
< row
: bytes
| entsdl_a5back_1
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "VARCHAR"
< column "SUBPARTITION_EXPRESSION" "VARCHAR"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "TEXT" "string"
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| entsdl_a5back_1
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "ENUM" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "ENUM" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "VARCHAR" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| dchecks
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| drules
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| ent_ab_t
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| host_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 131072
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts_groups
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hstgrp
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| interface
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_preproc
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| items
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 114688
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| maintenances
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media_type
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_group
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| role
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| users
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| valuemap
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
|
| 		SELECT TABLESPACE_NAME
| 		FROM information_schema.FILES
| 		WHERE TABLESPACE_NAME >= CONCAT(?, '/') AND TABLESPACE_NAME < CONCAT(?, '0')
: string
| entsdl_a5back_1
: string
| entsdl_a5back_1
< result
< column "TABLESPACE_NAME" "VARCHAR" "string"
< row
: bytes
| entsdl_a5back_1/changelog
< row
: bytes
| entsdl_a5back_1/connector
< row
: bytes
| entsdl_a5back_1/connector_tag
< row
: bytes
| entsdl_a5back_1/dchecks
< row
: bytes
| entsdl_a5back_1/drules
< row
: bytes
| entsdl_a5back_1/ent_ab_t
< row
: bytes
| entsdl_a5back_1/host_rtdata
< row
: bytes
| entsdl_a5back_1/hosts
< row
: bytes
| entsdl_a5back_1/hosts_groups
< row
: bytes
| entsdl_a5back_1/hstgrp
< row
: bytes
| entsdl_a5back_1/interface
< row
: bytes
| entsdl_a5back_1/item_preproc
< row
: bytes
| entsdl_a5back_1/item_tag
< row
: bytes
| entsdl_a5back_1/items
< row
: bytes
| entsdl_a5back_1/maintenances
< row
: bytes
| entsdl_a5back_1/media
< row
: bytes
| entsdl_a5back_1/media_type
< row
: bytes
| entsdl_a5back_1/proxy
< row
: bytes
| entsdl_a5back_1/proxy_group
< row
: bytes
| entsdl_a5back_1/proxy_rtdata
< row
: bytes
| entsdl_a5back_1/role
< row
: bytes
| entsdl_a5back_1/users
< row
: bytes
| entsdl_a5back_1/valuemap
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| entsdl_a5back_1
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSDLEnterpriseApplyBack default#7
> begin
< ok
> exec
| DROP TABLE `ent_ab_t`;
< ok 0 0
> exec
|
| ALTER TABLE `media_type` MODIFY COLUMN `smtp_helo` varchar(255) NOT NULL DEFAULT '';
< ok 0 0
> exec
|
| ALTER TABLE `users` ADD COLUMN `attempt_ip` varchar(39) NOT NULL DEFAULT '' AFTER `attempt_failed`;
< ok 0 0
> exec
|
| ALTER TABLE `users` ADD KEY `users_2` (`userdirectoryid`)
< ok 0 0
> commit
< ok

== TestSDLEnterpriseApplyBack default#8
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.0.46
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				INDEX_NAME,
| 				COLUMN_NAME,
| 				COLLATION,
| 				IFNULL(SUB_PART, -1),
| 				EXPRESSION,
| 				SEQ_IN_INDEX,
| 				INDEX_TYPE,
| 				NON_UNIQUE,
| 				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
| 				INDEX_COMMENT
| 			FROM information_schema.STATISTICS
| 			WHERE TABLE_SCHEMA = ?
| 			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "EXPRESSION" "TEXT"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "INT" "int32"
< column "CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END" "INT" "int32"
< column "INDEX_COMMENT" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| changelog_1
: bytes
| clock
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| changelog
: bytes
| PRIMARY
: bytes
| changelogid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| connector_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| PRIMARY
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| connector_tag_1
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| PRIMARY
: bytes
| connector_tagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| host_source
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| name_source
: bytes
| A
: int64 -1
: null
: int64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| PRIMARY
: bytes
| dcheckid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_1
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| PRIMARY
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| host_rtdata
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_1
: bytes
| host
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_2
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_3
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_4
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_5
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_6
: bytes
| name_upper
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_7
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_8
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_2
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| PRIMARY
: bytes
| hostgroupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| PRIMARY
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| ip
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| dns
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_3
: bytes
| available
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| PRIMARY
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| step
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| PRIMARY
: bytes
| item_preprocid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| item_tag_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| PRIMARY
: bytes
| itemtagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| key_
: bytes
| A
: int64 764
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_3
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_4
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_5
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_6
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_7
: bytes
| master_itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_8
: bytes
| key_
: bytes
| A
: int64 768
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| PRIMARY
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_since
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_till
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| PRIMARY
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_1
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_2
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_3
: bytes
| userdirectory_mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| PRIMARY
: bytes
| mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| media_type_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| PRIMARY
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_2
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| proxy_group
: bytes
| PRIMARY
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy_rtdata
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| PRIMARY
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| role_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| PRIMARY
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_1
: bytes
| username
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_2
: bytes
| userdirectoryid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_3
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| PRIMARY
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA,
| 			SRS_ID
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED INT" "uint32"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "TEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "TEXT" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "BLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< column "SRS_ID" "UNSIGNED INT"
< row
: bytes
| changelog
: bytes
| changelogid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| auto_increment
: null
< row
: bytes
| changelog
: bytes
| object
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| objectid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| operation
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| clock
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| connectorid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| protocol
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| data_type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| url
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_records
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_senders
: int64 7
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_attempts
: int64 8
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| timeout
: int64 9
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| http_proxy
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| authtype
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| username
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| password
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| token
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_peer
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_host
: int64 16
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_cert_file
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_file
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_password
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| description
: int64 20
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| status
: int64 21
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| tags_evaltype
: int64 22
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| item_value_type
: int64 23
: bytes
| '31'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| attempt_interval
: int64 24
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connector_tagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connectorid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| operator
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| value
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| dcheckid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| druleid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| key_
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmp_community
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| ports
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securityname
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securitylevel
: int64 8
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authpassphrase
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privpassphrase
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| uniq
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authprotocol
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privprotocol
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_contextname
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| host_source
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| name_source
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| allow_redirect
: int64 17
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| druleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| iprange
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| delay
: int64 5
: bytes
| '1h'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| status
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| concurrency_max
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| error
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| active_available
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| host
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| status
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_authtype
: int64 5
: bytes
| '-1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_privilege
: int64 6
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_username
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(16)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_password
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenanceid
: int64 9
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_from
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| flags
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| templateid
: int64 15
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| description
: int64 16
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_connect
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_accept
: int64 18
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_issuer
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_subject
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk_identity
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| discover
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| custom_interfaces
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| uuid
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name_upper
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_name
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_version
: int64 28
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxy_groupid
: int64 29
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| monitored_by
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostgroupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| groupid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| flags
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| type
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| interfaceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| main
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| type
: int64 4
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| useip
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| ip
: int64 6
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| dns
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| port
: int64 8
: bytes
| '10050'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| available
: int64 9
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| error
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| errors_from
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| disable_until
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| item_preprocid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| step
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| params
: int64 5
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler_params
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemtagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| value
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| itemid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| snmp_oid
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| hostid
: int64 4
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| name
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| key_
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| delay
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| history
: int64 8
: bytes
| '31d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trends
: int64 9
: bytes
| '365d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| value_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trapper_hosts
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| units
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| formula
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| logtimefmt
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| templateid
: int64 16
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| valuemapid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| params
: int64 18
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ipmi_sensor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| authtype
: int64 20
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| username
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| password
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| publickey
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| privatekey
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| flags
: int64 25
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| interfaceid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| inventory_link
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime
: int64 29
: bytes
| '7d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| evaltype
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| jmx_endpoint
: int64 31
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| master_itemid
: int64 32
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| timeout
: int64 33
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| url
: int64 34
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| query_fields
: int64 35
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| posts
: int64 36
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status_codes
: int64 37
: bytes
| '200'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| follow_redirects
: int64 38
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| post_type
: int64 39
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| http_proxy
: int64 40
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| headers
: int64 41
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| retrieve_mode
: int64 42
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| request_method
: int64 43
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| output_format
: int64 44
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_cert_file
: int64 45
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_file
: int64 46
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_password
: int64 47
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_peer
: int64 48
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_host
: int64 49
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| allow_traps
: int64 50
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| discover
: int64 51
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| uuid
: int64 52
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime_type
: int64 53
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime_type
: int64 54
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime
: int64 55
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenanceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenance_type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_since
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_till
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| tags_evaltype
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediaid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediatypeid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| sendto
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| active
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| severity
: int64 6
: bytes
| '63'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| period
: int64 7
: bytes
| '1-7,00:00-24:00'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userdirectory_mediaid
: int64 8
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| mediatypeid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_server
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_helo
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_email
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| exec_path
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| gsm_modem
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| username
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| passwd
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| status
: int64 11
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_port
: int64 12
: bytes
| '25'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_security
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_peer
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_host
: int64 15
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_authentication
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxsessions
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxattempts
: int64 18
: bytes
| '3'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| attempt_interval
: int64 19
: bytes
| '10s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| message_format
: int64 20
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| script
: int64 21
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| timeout
: int64 22
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| process_tags
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| show_event_menu
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_url
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_name
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| provider
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| operating_mode
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_connect
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_accept
: int64 6
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_issuer
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_subject
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk_identity
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| allowed_addresses
: int64 11
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| address
: int64 12
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| port
: int64 13
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| custom_timeouts
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_zabbix_agent
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_simple_check
: int64 16
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_snmp_agent
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_external_check
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_db_monitor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_http_agent
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_ssh_agent
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_telnet_agent
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_script
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_address
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_port
: int64 25
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxy_groupid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_browser
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| proxy_groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| description
: int64 3
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| failover_delay
: int64 4
: bytes
| '1m'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| min_online
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| lastaccess
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| version
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| compatibility
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| state
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| roleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| readonly
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| username
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| surname
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| passwd
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(60)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| url
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologin
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologout
: int64 8
: bytes
| '15m'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| lang
: int64 9
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(7)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| refresh
: int64 10
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| theme
: int64 11
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_failed
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_ip
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(39)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_clock
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| rows_per_page
: int64 15
: bytes
| '50'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| timezone
: int64 16
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(50)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| roleid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userdirectoryid
: int64 18
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| ts_provisioned
: int64 19
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| valuemapid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
> query
|
| 			SELECT
| 				tc.TABLE_NAME,
| 				cc.CONSTRAINT_NAME,
| 				cc.CHECK_CLAUSE,
| 				tc.ENFORCED
| 			FROM information_schema.CHECK_CONSTRAINTS cc
| 				JOIN information_schema.TABLE_CONSTRAINTS tc
| 					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
| 					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
| 			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
| 			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
| 		
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< column "ENFORCED" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "ENUM" "string"
< column "ACTION_TIMING" "ENUM" "string"
< column "ACTION_STATEMENT" "TEXT" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< row
: bytes
| connector_insert
: bytes
| connector
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,new.connectorid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_update
: bytes
| connector
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_delete
: bytes
| connector
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_insert
: bytes
| connector_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,new.connector_tagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_update
: bytes
| connector_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_delete
: bytes
| connector_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_insert
: bytes
| dchecks
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,new.dcheckid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_update
: bytes
| dchecks
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_delete
: bytes
| dchecks
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_insert
: bytes
| drules
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,new.druleid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_update
: bytes
| drules
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_delete
: bytes
| drules
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| set new.name_upper=upper(new.name)
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,new.hostid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| BEFORE
: bytes
| begin
| if new.name<>old.name
| then
| set new.name_upper=upper(new.name);
| end if;
| end
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_delete
: bytes
| hosts
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_insert
: bytes
| item_preproc
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,new.item_preprocid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_update
: bytes
| item_preproc
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_delete
: bytes
| item_preproc
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_insert
: bytes
| item_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,new.itemtagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_update
: bytes
| item_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_delete
: bytes
| item_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_insert
: bytes
| items
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,new.itemid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_update
: bytes
| items
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_delete
: bytes
| items
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_insert
: bytes
| proxy
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,new.proxyid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_update
: bytes
| proxy
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_delete
: bytes
| proxy
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_insert
: bytes
| proxy_group
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,new.proxy_groupid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_update
: bytes
| proxy_group
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_delete
: bytes
| proxy_group
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "ENUM" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
< column "DELETE_RULE" "ENUM" "string"
< column "UPDATE_RULE" "ENUM" "string"
< column "MATCH_OPTION" "ENUM" "string"
< row
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connector
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| drules
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenances
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| hstgrp
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_1
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_2
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemap
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_4
: bytes
| interface
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_5
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_1
: bytes
| users
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_2
: bytes
| media_type
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxy
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| users
: bytes
| c_users_1
: bytes
| role
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< row
: bytes
| entsdl_a5back_1
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connectorid
: bytes
| entsdl_a5back_1
: bytes
| connectorid
< row
: bytes
| entsdl_a5back_1
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| druleid
: bytes
| entsdl_a5back_1
: bytes
| druleid
< row
: bytes
| entsdl_a5back_1
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenanceid
: bytes
| entsdl_a5back_1
: bytes
| maintenanceid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| groupid
: bytes
| entsdl_a5back_1
: bytes
| groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_2
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemapid
: bytes
| entsdl_a5back_1
: bytes
| valuemapid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_4
: bytes
| interfaceid
: bytes
| entsdl_a5back_1
: bytes
| interfaceid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_5
: bytes
| master_itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_1
: bytes
| userid
: bytes
| entsdl_a5back_1
: bytes
| userid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_2
: bytes
| mediatypeid
: bytes
| entsdl_a5back_1
: bytes
| mediatypeid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| users
: bytes
| c_users_1
: bytes
| roleid
: bytes
| entsdl_a5back_1
: bytes
| roleid
< row
: bytes
| entsdl_a5back_1
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "VARCHAR"
< column "SUBPARTITION_EXPRESSION" "VARCHAR"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "TEXT" "string"
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| entsdl_a5back_1
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "ENUM" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "ENUM" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "VARCHAR" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| dchecks
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| drules
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| host_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 131072
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts_groups
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hstgrp
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| interface
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_preproc
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| items
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 114688
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| maintenances
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media_type
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_group
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| role
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| users
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| valuemap
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
|
| 		SELECT TABLESPACE_NAME
| 		FROM information_schema.FILES
| 		WHERE TABLESPACE_NAME >= CONCAT(?, '/') AND TABLESPACE_NAME < CONCAT(?, '0')
: string
| entsdl_a5back_1
: string
| entsdl_a5back_1
< result
< column "TABLESPACE_NAME" "VARCHAR" "string"
< row
: bytes
| entsdl_a5back_1/changelog
< row
: bytes
| entsdl_a5back_1/connector
< row
: bytes
| entsdl_a5back_1/connector_tag
< row
: bytes
| entsdl_a5back_1/dchecks
< row
: bytes
| entsdl_a5back_1/drules
< row
: bytes
| entsdl_a5back_1/host_rtdata
< row
: bytes
| entsdl_a5back_1/hosts
< row
: bytes
| entsdl_a5back_1/hosts_groups
< row
: bytes
| entsdl_a5back_1/hstgrp
< row
: bytes
| entsdl_a5back_1/interface
< row
: bytes
| entsdl_a5back_1/item_preproc
< row
: bytes
| entsdl_a5back_1/item_tag
< row
: bytes
| entsdl_a5back_1/items
< row
: bytes
| entsdl_a5back_1/maintenances
< row
: bytes
| entsdl_a5back_1/media
< row
: bytes
| entsdl_a5back_1/media_type
< row
: bytes
| entsdl_a5back_1/proxy
< row
: bytes
| entsdl_a5back_1/proxy_group
< row
: bytes
| entsdl_a5back_1/proxy_rtdata
< row
: bytes
| entsdl_a5back_1/role
< row
: bytes
| entsdl_a5back_1/users
< row
: bytes
| entsdl_a5back_1/valuemap
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| entsdl_a5back_1
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSDLEnterpriseApplyBack default#9
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 8.0.46
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				INDEX_NAME,
| 				COLUMN_NAME,
| 				COLLATION,
| 				IFNULL(SUB_PART, -1),
| 				EXPRESSION,
| 				SEQ_IN_INDEX,
| 				INDEX_TYPE,
| 				NON_UNIQUE,
| 				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
| 				INDEX_COMMENT
| 			FROM information_schema.STATISTICS
| 			WHERE TABLE_SCHEMA = ?
| 			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "EXPRESSION" "TEXT"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "INT" "int32"
< column "CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END" "INT" "int32"
< column "INDEX_COMMENT" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| changelog_1
: bytes
| clock
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| changelog
: bytes
| PRIMARY
: bytes
| changelogid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| connector_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector
: bytes
| PRIMARY
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| connector_tag_1
: bytes
| connectorid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| connector_tag
: bytes
| PRIMARY
: bytes
| connector_tagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| host_source
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| dchecks_1
: bytes
| name_source
: bytes
| A
: int64 -1
: null
: int64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| dchecks
: bytes
| PRIMARY
: bytes
| dcheckid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_1
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| drules_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| drules
: bytes
| PRIMARY
: bytes
| druleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| host_rtdata
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_1
: bytes
| host
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_2
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_3
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_4
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_5
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_6
: bytes
| name_upper
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_7
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| hosts_8
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts
: bytes
| PRIMARY
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_1
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| hosts_groups_2
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| hosts_groups
: bytes
| PRIMARY
: bytes
| hostgroupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| hstgrp_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| hstgrp
: bytes
| PRIMARY
: bytes
| groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_1
: bytes
| type
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| ip
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_2
: bytes
| dns
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| interface_3
: bytes
| available
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| interface
: bytes
| PRIMARY
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| item_preproc_1
: bytes
| step
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_preproc
: bytes
| PRIMARY
: bytes
| item_preprocid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| item_tag_1
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| item_tag
: bytes
| PRIMARY
: bytes
| itemtagid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_1
: bytes
| key_
: bytes
| A
: int64 764
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_3
: bytes
| status
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_4
: bytes
| templateid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_5
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_6
: bytes
| interfaceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_7
: bytes
| master_itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| items_8
: bytes
| key_
: bytes
| A
: int64 768
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| items
: bytes
| PRIMARY
: bytes
| itemid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_since
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_1
: bytes
| active_till
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| maintenances_2
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| maintenances
: bytes
| PRIMARY
: bytes
| maintenanceid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_1
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_2
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| media_3
: bytes
| userdirectory_mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| media
: bytes
| PRIMARY
: bytes
| mediaid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| media_type_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| media_type
: bytes
| PRIMARY
: bytes
| mediatypeid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy
: bytes
| proxy_2
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| proxy_group
: bytes
| PRIMARY
: bytes
| proxy_groupid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| proxy_rtdata
: bytes
| PRIMARY
: bytes
| proxyid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| PRIMARY
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| role
: bytes
| role_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| PRIMARY
: bytes
| userid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_1
: bytes
| username
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_2
: bytes
| userdirectoryid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| users
: bytes
| users_3
: bytes
| roleid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| PRIMARY
: bytes
| valuemapid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| hostid
: bytes
| A
: int64 -1
: null
: int64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| valuemap
: bytes
| valuemap_1
: bytes
| name
: bytes
| A
: int64 -1
: null
: int64 2
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA,
| 			SRS_ID
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED INT" "uint32"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "TEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "TEXT" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "BLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< column "SRS_ID" "UNSIGNED INT"
< row
: bytes
| changelog
: bytes
| changelogid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| auto_increment
: null
< row
: bytes
| changelog
: bytes
| object
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| objectid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| operation
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| changelog
: bytes
| clock
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| connectorid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| protocol
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| data_type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| url
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_records
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_senders
: int64 7
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| max_attempts
: int64 8
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| timeout
: int64 9
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| http_proxy
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| authtype
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| username
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| password
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| token
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_peer
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| verify_host
: int64 16
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_cert_file
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_file
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| ssl_key_password
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| description
: int64 20
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| status
: int64 21
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| tags_evaltype
: int64 22
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| item_value_type
: int64 23
: bytes
| '31'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector
: bytes
| attempt_interval
: int64 24
: bytes
| '5s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connector_tagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| connectorid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| operator
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| connector_tag
: bytes
| value
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| dcheckid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| druleid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| key_
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmp_community
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| ports
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securityname
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_securitylevel
: int64 8
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authpassphrase
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privpassphrase
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| uniq
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_authprotocol
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_privprotocol
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| snmpv3_contextname
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| host_source
: int64 15
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| name_source
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| dchecks
: bytes
| allow_redirect
: int64 17
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| druleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| iprange
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| delay
: int64 5
: bytes
| '1h'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| status
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| concurrency_max
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| drules
: bytes
| error
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| host_rtdata
: bytes
| active_available
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| hostid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxyid
: int64 2
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| host
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| status
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_authtype
: int64 5
: bytes
| '-1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_privilege
: int64 6
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_username
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(16)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| ipmi_password
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenanceid
: int64 9
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| maintenance_from
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| flags
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| templateid
: int64 15
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| description
: int64 16
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_connect
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_accept
: int64 18
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_issuer
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_subject
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk_identity
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| tls_psk
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| discover
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| custom_interfaces
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| uuid
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| name_upper
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_name
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| vendor_version
: int64 28
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| proxy_groupid
: int64 29
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts
: bytes
| monitored_by
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostgroupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hosts_groups
: bytes
| groupid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| flags
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| hstgrp
: bytes
| type
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| interfaceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| main
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| type
: int64 4
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| useip
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| ip
: int64 6
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| dns
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| port
: int64 8
: bytes
| '10050'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| available
: int64 9
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| error
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| errors_from
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| interface
: bytes
| disable_until
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| item_preprocid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| step
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| type
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| params
: int64 5
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_preproc
: bytes
| error_handler_params
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemtagid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| itemid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| tag
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| item_tag
: bytes
| value
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| itemid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| snmp_oid
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| hostid
: int64 4
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| name
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| key_
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| delay
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| history
: int64 8
: bytes
| '31d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trends
: int64 9
: bytes
| '365d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status
: int64 10
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| value_type
: int64 11
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| trapper_hosts
: int64 12
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| units
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| formula
: int64 14
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| logtimefmt
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| templateid
: int64 16
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| valuemapid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| params
: int64 18
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ipmi_sensor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| authtype
: int64 20
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| username
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| password
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| publickey
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| privatekey
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| flags
: int64 25
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| interfaceid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| inventory_link
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime
: int64 29
: bytes
| '7d'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| evaltype
: int64 30
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| jmx_endpoint
: int64 31
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| master_itemid
: int64 32
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| timeout
: int64 33
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| url
: int64 34
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| query_fields
: int64 35
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| posts
: int64 36
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| status_codes
: int64 37
: bytes
| '200'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| follow_redirects
: int64 38
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| post_type
: int64 39
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| http_proxy
: int64 40
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| headers
: int64 41
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| retrieve_mode
: int64 42
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| request_method
: int64 43
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| output_format
: int64 44
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_cert_file
: int64 45
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_file
: int64 46
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| ssl_key_password
: int64 47
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_peer
: int64 48
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| verify_host
: int64 49
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| allow_traps
: int64 50
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| discover
: int64 51
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| uuid
: int64 52
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| lifetime_type
: int64 53
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime_type
: int64 54
: bytes
| '2'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| items
: bytes
| enabled_lifetime
: int64 55
: bytes
| '0'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenanceid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| maintenance_type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_since
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| active_till
: int64 6
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| maintenances
: bytes
| tags_evaltype
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediaid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| mediatypeid
: int64 3
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| sendto
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| active
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| severity
: int64 6
: bytes
| '63'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| period
: int64 7
: bytes
| '1-7,00:00-24:00'
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media
: bytes
| userdirectory_mediaid
: int64 8
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| mediatypeid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| type
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_server
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_helo
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_email
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| exec_path
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| gsm_modem
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| username
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| passwd
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| status
: int64 11
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_port
: int64 12
: bytes
| '25'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_security
: int64 13
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_peer
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_verify_host
: int64 15
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| smtp_authentication
: int64 16
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxsessions
: int64 17
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| maxattempts
: int64 18
: bytes
| '3'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| attempt_interval
: int64 19
: bytes
| '10s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| message_format
: int64 20
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| script
: int64 21
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| timeout
: int64 22
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| process_tags
: int64 23
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| show_event_menu
: int64 24
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_url
: int64 25
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| event_menu_name
: int64 26
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| description
: int64 27
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| media_type
: bytes
| provider
: int64 28
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| operating_mode
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| description
: int64 4
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_connect
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_accept
: int64 6
: bytes
| '1'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_issuer
: int64 7
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_subject
: int64 8
: bytes
| ''
: bytes
| NO
: bytes
| varchar(1024)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk_identity
: int64 9
: bytes
| ''
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| tls_psk
: int64 10
: bytes
| ''
: bytes
| NO
: bytes
| varchar(512)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| allowed_addresses
: int64 11
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| address
: int64 12
: bytes
| '127.0.0.1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| port
: int64 13
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| custom_timeouts
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_zabbix_agent
: int64 15
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_simple_check
: int64 16
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_snmp_agent
: int64 17
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_external_check
: int64 18
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_db_monitor
: int64 19
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_http_agent
: int64 20
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_ssh_agent
: int64 21
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_telnet_agent
: int64 22
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_script
: int64 23
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_address
: int64 24
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| local_port
: int64 25
: bytes
| '10051'
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| proxy_groupid
: int64 26
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy
: bytes
| timeout_browser
: int64 27
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| proxy_groupid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| description
: int64 3
: null
: bytes
| NO
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| failover_delay
: int64 4
: bytes
| '1m'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_group
: bytes
| min_online
: int64 5
: bytes
| '1'
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| proxyid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| lastaccess
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| version
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| compatibility
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| proxy_rtdata
: bytes
| state
: int64 5
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| roleid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| name
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(255)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| type
: int64 3
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| role
: bytes
| readonly
: int64 4
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| username
: int64 2
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| surname
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| passwd
: int64 5
: bytes
| ''
: bytes
| NO
: bytes
| varchar(60)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| url
: int64 6
: bytes
| ''
: bytes
| NO
: bytes
| varchar(2048)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologin
: int64 7
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| autologout
: int64 8
: bytes
| '15m'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| lang
: int64 9
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(7)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| refresh
: int64 10
: bytes
| '30s'
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| theme
: int64 11
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_failed
: int64 12
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_ip
: int64 13
: bytes
| ''
: bytes
| NO
: bytes
| varchar(39)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| attempt_clock
: int64 14
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| rows_per_page
: int64 15
: bytes
| '50'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| timezone
: int64 16
: bytes
| 'default'
: bytes
| NO
: bytes
| varchar(50)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| roleid
: int64 17
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| userdirectoryid
: int64 18
: null
: bytes
| YES
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| users
: bytes
| ts_provisioned
: int64 19
: bytes
| '0'
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| valuemapid
: int64 1
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| hostid
: int64 2
: null
: bytes
| NO
: bytes
| bigint unsigned
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| name
: int64 3
: bytes
| ''
: bytes
| NO
: bytes
| varchar(64)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| valuemap
: bytes
| uuid
: int64 4
: bytes
| ''
: bytes
| NO
: bytes
| varchar(32)
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
> query
|
| 			SELECT
| 				tc.TABLE_NAME,
| 				cc.CONSTRAINT_NAME,
| 				cc.CHECK_CLAUSE,
| 				tc.ENFORCED
| 			FROM information_schema.CHECK_CONSTRAINTS cc
| 				JOIN information_schema.TABLE_CONSTRAINTS tc
| 					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
| 					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
| 			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
| 			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
| 		
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< column "ENFORCED" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "ENUM" "string"
< column "ACTION_TIMING" "ENUM" "string"
< column "ACTION_STATEMENT" "TEXT" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< row
: bytes
| connector_insert
: bytes
| connector
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,new.connectorid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_update
: bytes
| connector
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_delete
: bytes
| connector
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (17,old.connectorid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_insert
: bytes
| connector_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,new.connector_tagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_update
: bytes
| connector_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| connector_tag_delete
: bytes
| connector_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (18,old.connector_tagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_insert
: bytes
| dchecks
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,new.dcheckid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_update
: bytes
| dchecks
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| dchecks_delete
: bytes
| dchecks
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (10,old.dcheckid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_insert
: bytes
| drules
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,new.druleid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_update
: bytes
| drules
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| drules_delete
: bytes
| drules
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (9,old.druleid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| set new.name_upper=upper(new.name)
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_insert
: bytes
| hosts
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,new.hostid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_name_upper_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| BEFORE
: bytes
| begin
| if new.name<>old.name
| then
| set new.name_upper=upper(new.name);
| end if;
| end
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_update
: bytes
| hosts
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| hosts_delete
: bytes
| hosts
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (1,old.hostid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_insert
: bytes
| item_preproc
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,new.item_preprocid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_update
: bytes
| item_preproc
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_preproc_delete
: bytes
| item_preproc
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (8,old.item_preprocid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_insert
: bytes
| item_tag
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,new.itemtagid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_update
: bytes
| item_tag
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| item_tag_delete
: bytes
| item_tag
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (4,old.itemtagid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_insert
: bytes
| items
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,new.itemid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_update
: bytes
| items
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| items_delete
: bytes
| items
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (3,old.itemid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_insert
: bytes
| proxy
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,new.proxyid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_update
: bytes
| proxy
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_delete
: bytes
| proxy
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (19,old.proxyid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_insert
: bytes
| proxy_group
: bytes
| INSERT
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,new.proxy_groupid,1,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_update
: bytes
| proxy_group
: bytes
| UPDATE
: bytes
| AFTER
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,2,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| proxy_group_delete
: bytes
| proxy_group
: bytes
| DELETE
: bytes
| BEFORE
: bytes
| insert into changelog (object,objectid,operation,clock)
| values (20,old.proxy_groupid,3,unix_timestamp())
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "ENUM" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
< column "DELETE_RULE" "ENUM" "string"
< column "UPDATE_RULE" "ENUM" "string"
< column "MATCH_OPTION" "ENUM" "string"
< row
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connector
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| drules
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxy
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenances
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| hstgrp
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_1
: bytes
| hosts
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_2
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemap
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_4
: bytes
| interface
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| items
: bytes
| c_items_5
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| items
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_1
: bytes
| users
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| media
: bytes
| c_media_2
: bytes
| media_type
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_group
: bytes
| NO ACTION
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxy
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| users
: bytes
| c_users_1
: bytes
| role
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
< row
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hosts
: bytes
| CASCADE
: bytes
| NO ACTION
: bytes
| NONE
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< row
: bytes
| entsdl_a5back_1
: bytes
| connector_tag
: bytes
| c_connector_tag_1
: bytes
| connectorid
: bytes
| entsdl_a5back_1
: bytes
| connectorid
< row
: bytes
| entsdl_a5back_1
: bytes
| dchecks
: bytes
| c_dchecks_1
: bytes
| druleid
: bytes
| entsdl_a5back_1
: bytes
| druleid
< row
: bytes
| entsdl_a5back_1
: bytes
| drules
: bytes
| c_drules_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| host_rtdata
: bytes
| c_host_rtdata_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_2
: bytes
| maintenanceid
: bytes
| entsdl_a5back_1
: bytes
| maintenanceid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_3
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts
: bytes
| c_hosts_4
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| hosts_groups
: bytes
| c_hosts_groups_2
: bytes
| groupid
: bytes
| entsdl_a5back_1
: bytes
| groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| interface
: bytes
| c_interface_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_preproc
: bytes
| c_item_preproc_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| item_tag
: bytes
| c_item_tag_1
: bytes
| itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_2
: bytes
| templateid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_3
: bytes
| valuemapid
: bytes
| entsdl_a5back_1
: bytes
| valuemapid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_4
: bytes
| interfaceid
: bytes
| entsdl_a5back_1
: bytes
| interfaceid
< row
: bytes
| entsdl_a5back_1
: bytes
| items
: bytes
| c_items_5
: bytes
| master_itemid
: bytes
| entsdl_a5back_1
: bytes
| itemid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_1
: bytes
| userid
: bytes
| entsdl_a5back_1
: bytes
| userid
< row
: bytes
| entsdl_a5back_1
: bytes
| media
: bytes
| c_media_2
: bytes
| mediatypeid
: bytes
| entsdl_a5back_1
: bytes
| mediatypeid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy
: bytes
| c_proxy_1
: bytes
| proxy_groupid
: bytes
| entsdl_a5back_1
: bytes
| proxy_groupid
< row
: bytes
| entsdl_a5back_1
: bytes
| proxy_rtdata
: bytes
| c_proxy_rtdata_1
: bytes
| proxyid
: bytes
| entsdl_a5back_1
: bytes
| proxyid
< row
: bytes
| entsdl_a5back_1
: bytes
| users
: bytes
| c_users_1
: bytes
| roleid
: bytes
| entsdl_a5back_1
: bytes
| roleid
< row
: bytes
| entsdl_a5back_1
: bytes
| valuemap
: bytes
| c_valuemap_1
: bytes
| hostid
: bytes
| entsdl_a5back_1
: bytes
| hostid
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "VARCHAR"
< column "SUBPARTITION_EXPRESSION" "VARCHAR"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "TEXT" "string"
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| entsdl_a5back_1
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "ENUM" "string"
< column "SQL_MODE" "SET" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| entsdl_a5back_1
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "ENUM" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "VARCHAR" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| changelog
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| connector_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| dchecks
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| drules
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| host_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 131072
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hosts_groups
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| hstgrp
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| interface
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_preproc
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| item_tag
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| items
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 114688
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| maintenances
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| media_type
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_group
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| proxy_rtdata
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| role
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| users
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 49152
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| valuemap
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_0900_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 16384
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
|
| 		SELECT TABLESPACE_NAME
| 		FROM information_schema.FILES
| 		WHERE TABLESPACE_NAME >= CONCAT(?, '/') AND TABLESPACE_NAME < CONCAT(?, '0')
: string
| entsdl_a5back_1
: string
| entsdl_a5back_1
< result
< column "TABLESPACE_NAME" "VARCHAR" "string"
< row
: bytes
| entsdl_a5back_1/changelog
< row
: bytes
| entsdl_a5back_1/connector
< row
: bytes
| entsdl_a5back_1/connector_tag
< row
: bytes
| entsdl_a5back_1/dchecks
< row
: bytes
| entsdl_a5back_1/drules
< row
: bytes
| entsdl_a5back_1/host_rtdata
< row
: bytes
| entsdl_a5back_1/hosts
< row
: bytes
| entsdl_a5back_1/hosts_groups
< row
: bytes
| entsdl_a5back_1/hstgrp
< row
: bytes
| entsdl_a5back_1/interface
< row
: bytes
| entsdl_a5back_1/item_preproc
< row
: bytes
| entsdl_a5back_1/item_tag
< row
: bytes
| entsdl_a5back_1/items
< row
: bytes
| entsdl_a5back_1/maintenances
< row
: bytes
| entsdl_a5back_1/media
< row
: bytes
| entsdl_a5back_1/media_type
< row
: bytes
| entsdl_a5back_1/proxy
< row
: bytes
| entsdl_a5back_1/proxy_group
< row
: bytes
| entsdl_a5back_1/proxy_rtdata
< row
: bytes
| entsdl_a5back_1/role
< row
: bytes
| entsdl_a5back_1/users
< row
: bytes
| entsdl_a5back_1/valuemap
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| entsdl_a5back_1
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
