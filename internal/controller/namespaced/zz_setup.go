/*
Copyright 2022 Upbound Inc.
Copyright 2023 Jakob Schlagenhaufer, Jan Dittrich
Copyright 2025 Yannick Schlosser, Jan Dittrich
Copyright 2026 Yannick Schlosser
*/

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	qosassociationv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/blockstorage/qosassociationv3"
	qosv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/blockstorage/qosv3"
	quotasetv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/blockstorage/quotasetv3"
	volumeattachv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/blockstorage/volumeattachv3"
	volumetypeaccessv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/blockstorage/volumetypeaccessv3"
	volumetypev3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/blockstorage/volumetypev3"
	volumev3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/blockstorage/volumev3"
	aggregatev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/aggregatev2"
	flavoraccessv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/flavoraccessv2"
	flavorv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/flavorv2"
	instancev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/instancev2"
	interfaceattachv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/interfaceattachv2"
	keypairv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/keypairv2"
	quotasetv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/quotasetv2"
	servergroupv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/servergroupv2"
	volumeattachv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/compute/volumeattachv2"
	clustertemplatev1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/containerinfra/clustertemplatev1"
	clusterv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/containerinfra/clusterv1"
	nodegroupv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/containerinfra/nodegroupv1"
	configurationv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/db/configurationv1"
	databasev1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/db/databasev1"
	instancev1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/db/instancev1"
	userv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/db/userv1"
	recordsetv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/dns/recordsetv2"
	transferacceptv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/dns/transferacceptv2"
	transferrequestv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/dns/transferrequestv2"
	zonev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/dns/zonev2"
	groupv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/fw/groupv2"
	policyv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/fw/policyv2"
	rulev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/fw/rulev2"
	applicationcredentialv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/applicationcredentialv3"
	ec2credentialv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/ec2credentialv3"
	endpointv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/endpointv3"
	groupv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/groupv3"
	inheritroleassignmentv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/inheritroleassignmentv3"
	projectv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/projectv3"
	roleassignmentv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/roleassignmentv3"
	rolev3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/rolev3"
	servicev3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/servicev3"
	usermembershipv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/usermembershipv3"
	userv3 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/identity/userv3"
	imageaccessacceptv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/images/imageaccessacceptv2"
	imageaccessv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/images/imageaccessv2"
	imagev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/images/imagev2"
	containerv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/keymanager/containerv1"
	orderv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/keymanager/orderv1"
	secretv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/keymanager/secretv1"
	l7policyv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/l7policyv2"
	l7rulev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/l7rulev2"
	listenerv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/listenerv2"
	loadbalancerv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/loadbalancerv2"
	membersv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/membersv2"
	memberv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/memberv2"
	monitorv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/monitorv2"
	poolv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/poolv2"
	quotav2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/lb/quotav2"
	addressscopev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/addressscopev2"
	floatingipassociatev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/floatingipassociatev2"
	floatingipv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/floatingipv2"
	networkv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/networkv2"
	portforwardingv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/portforwardingv2"
	portsecgroupassociatev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/portsecgroupassociatev2"
	portv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/portv2"
	qosbandwidthlimitrulev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/qosbandwidthlimitrulev2"
	qosdscpmarkingrulev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/qosdscpmarkingrulev2"
	qosminimumbandwidthrulev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/qosminimumbandwidthrulev2"
	qospolicyv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/qospolicyv2"
	quotav2networking "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/quotav2"
	rbacpolicyv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/rbacpolicyv2"
	routerinterfacev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/routerinterfacev2"
	routerroutev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/routerroutev2"
	routerv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/routerv2"
	secgrouprulev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/secgrouprulev2"
	secgroupv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/secgroupv2"
	subnetpoolv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/subnetpoolv2"
	subnetroutev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/subnetroutev2"
	subnetv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/subnetv2"
	trunkv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/networking/trunkv2"
	containerv1objectstorage "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/objectstorage/containerv1"
	objectv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/objectstorage/objectv1"
	tempurlv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/objectstorage/tempurlv1"
	stackv1 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/orchestration/stackv1"
	providerconfig "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/providerconfig"
	securityservicev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/sharedfilesystem/securityservicev2"
	shareaccessv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/sharedfilesystem/shareaccessv2"
	sharenetworkv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/sharedfilesystem/sharenetworkv2"
	sharev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/sharedfilesystem/sharev2"
	endpointgroupv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/vpnaas/endpointgroupv2"
	ikepolicyv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/vpnaas/ikepolicyv2"
	ipsecpolicyv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/vpnaas/ipsecpolicyv2"
	servicev2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/vpnaas/servicev2"
	siteconnectionv2 "github.com/crossplane-contrib/provider-openstack/internal/controller/namespaced/vpnaas/siteconnectionv2"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		qosassociationv3.Setup,
		qosv3.Setup,
		quotasetv3.Setup,
		volumeattachv3.Setup,
		volumetypeaccessv3.Setup,
		volumetypev3.Setup,
		volumev3.Setup,
		aggregatev2.Setup,
		flavoraccessv2.Setup,
		flavorv2.Setup,
		instancev2.Setup,
		interfaceattachv2.Setup,
		keypairv2.Setup,
		quotasetv2.Setup,
		servergroupv2.Setup,
		volumeattachv2.Setup,
		clustertemplatev1.Setup,
		clusterv1.Setup,
		nodegroupv1.Setup,
		configurationv1.Setup,
		databasev1.Setup,
		instancev1.Setup,
		userv1.Setup,
		recordsetv2.Setup,
		transferacceptv2.Setup,
		transferrequestv2.Setup,
		zonev2.Setup,
		groupv2.Setup,
		policyv2.Setup,
		rulev2.Setup,
		applicationcredentialv3.Setup,
		ec2credentialv3.Setup,
		endpointv3.Setup,
		groupv3.Setup,
		inheritroleassignmentv3.Setup,
		projectv3.Setup,
		roleassignmentv3.Setup,
		rolev3.Setup,
		servicev3.Setup,
		usermembershipv3.Setup,
		userv3.Setup,
		imageaccessacceptv2.Setup,
		imageaccessv2.Setup,
		imagev2.Setup,
		containerv1.Setup,
		orderv1.Setup,
		secretv1.Setup,
		l7policyv2.Setup,
		l7rulev2.Setup,
		listenerv2.Setup,
		loadbalancerv2.Setup,
		membersv2.Setup,
		memberv2.Setup,
		monitorv2.Setup,
		poolv2.Setup,
		quotav2.Setup,
		addressscopev2.Setup,
		floatingipassociatev2.Setup,
		floatingipv2.Setup,
		networkv2.Setup,
		portforwardingv2.Setup,
		portsecgroupassociatev2.Setup,
		portv2.Setup,
		qosbandwidthlimitrulev2.Setup,
		qosdscpmarkingrulev2.Setup,
		qosminimumbandwidthrulev2.Setup,
		qospolicyv2.Setup,
		quotav2networking.Setup,
		rbacpolicyv2.Setup,
		routerinterfacev2.Setup,
		routerroutev2.Setup,
		routerv2.Setup,
		secgrouprulev2.Setup,
		secgroupv2.Setup,
		subnetpoolv2.Setup,
		subnetroutev2.Setup,
		subnetv2.Setup,
		trunkv2.Setup,
		containerv1objectstorage.Setup,
		objectv1.Setup,
		tempurlv1.Setup,
		stackv1.Setup,
		providerconfig.Setup,
		securityservicev2.Setup,
		shareaccessv2.Setup,
		sharenetworkv2.Setup,
		sharev2.Setup,
		endpointgroupv2.Setup,
		ikepolicyv2.Setup,
		ipsecpolicyv2.Setup,
		servicev2.Setup,
		siteconnectionv2.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		qosassociationv3.SetupGated,
		qosv3.SetupGated,
		quotasetv3.SetupGated,
		volumeattachv3.SetupGated,
		volumetypeaccessv3.SetupGated,
		volumetypev3.SetupGated,
		volumev3.SetupGated,
		aggregatev2.SetupGated,
		flavoraccessv2.SetupGated,
		flavorv2.SetupGated,
		instancev2.SetupGated,
		interfaceattachv2.SetupGated,
		keypairv2.SetupGated,
		quotasetv2.SetupGated,
		servergroupv2.SetupGated,
		volumeattachv2.SetupGated,
		clustertemplatev1.SetupGated,
		clusterv1.SetupGated,
		nodegroupv1.SetupGated,
		configurationv1.SetupGated,
		databasev1.SetupGated,
		instancev1.SetupGated,
		userv1.SetupGated,
		recordsetv2.SetupGated,
		transferacceptv2.SetupGated,
		transferrequestv2.SetupGated,
		zonev2.SetupGated,
		groupv2.SetupGated,
		policyv2.SetupGated,
		rulev2.SetupGated,
		applicationcredentialv3.SetupGated,
		ec2credentialv3.SetupGated,
		endpointv3.SetupGated,
		groupv3.SetupGated,
		inheritroleassignmentv3.SetupGated,
		projectv3.SetupGated,
		roleassignmentv3.SetupGated,
		rolev3.SetupGated,
		servicev3.SetupGated,
		usermembershipv3.SetupGated,
		userv3.SetupGated,
		imageaccessacceptv2.SetupGated,
		imageaccessv2.SetupGated,
		imagev2.SetupGated,
		containerv1.SetupGated,
		orderv1.SetupGated,
		secretv1.SetupGated,
		l7policyv2.SetupGated,
		l7rulev2.SetupGated,
		listenerv2.SetupGated,
		loadbalancerv2.SetupGated,
		membersv2.SetupGated,
		memberv2.SetupGated,
		monitorv2.SetupGated,
		poolv2.SetupGated,
		quotav2.SetupGated,
		addressscopev2.SetupGated,
		floatingipassociatev2.SetupGated,
		floatingipv2.SetupGated,
		networkv2.SetupGated,
		portforwardingv2.SetupGated,
		portsecgroupassociatev2.SetupGated,
		portv2.SetupGated,
		qosbandwidthlimitrulev2.SetupGated,
		qosdscpmarkingrulev2.SetupGated,
		qosminimumbandwidthrulev2.SetupGated,
		qospolicyv2.SetupGated,
		quotav2networking.SetupGated,
		rbacpolicyv2.SetupGated,
		routerinterfacev2.SetupGated,
		routerroutev2.SetupGated,
		routerv2.SetupGated,
		secgrouprulev2.SetupGated,
		secgroupv2.SetupGated,
		subnetpoolv2.SetupGated,
		subnetroutev2.SetupGated,
		subnetv2.SetupGated,
		trunkv2.SetupGated,
		containerv1objectstorage.SetupGated,
		objectv1.SetupGated,
		tempurlv1.SetupGated,
		stackv1.SetupGated,
		providerconfig.SetupGated,
		securityservicev2.SetupGated,
		shareaccessv2.SetupGated,
		sharenetworkv2.SetupGated,
		sharev2.SetupGated,
		endpointgroupv2.SetupGated,
		ikepolicyv2.SetupGated,
		ipsecpolicyv2.SetupGated,
		servicev2.SetupGated,
		siteconnectionv2.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		qosassociationv3.SetupWebhookWithManager,
		qosv3.SetupWebhookWithManager,
		quotasetv3.SetupWebhookWithManager,
		volumeattachv3.SetupWebhookWithManager,
		volumetypeaccessv3.SetupWebhookWithManager,
		volumetypev3.SetupWebhookWithManager,
		volumev3.SetupWebhookWithManager,
		aggregatev2.SetupWebhookWithManager,
		flavoraccessv2.SetupWebhookWithManager,
		flavorv2.SetupWebhookWithManager,
		instancev2.SetupWebhookWithManager,
		interfaceattachv2.SetupWebhookWithManager,
		keypairv2.SetupWebhookWithManager,
		quotasetv2.SetupWebhookWithManager,
		servergroupv2.SetupWebhookWithManager,
		volumeattachv2.SetupWebhookWithManager,
		clustertemplatev1.SetupWebhookWithManager,
		clusterv1.SetupWebhookWithManager,
		nodegroupv1.SetupWebhookWithManager,
		configurationv1.SetupWebhookWithManager,
		databasev1.SetupWebhookWithManager,
		instancev1.SetupWebhookWithManager,
		userv1.SetupWebhookWithManager,
		recordsetv2.SetupWebhookWithManager,
		transferacceptv2.SetupWebhookWithManager,
		transferrequestv2.SetupWebhookWithManager,
		zonev2.SetupWebhookWithManager,
		groupv2.SetupWebhookWithManager,
		policyv2.SetupWebhookWithManager,
		rulev2.SetupWebhookWithManager,
		applicationcredentialv3.SetupWebhookWithManager,
		ec2credentialv3.SetupWebhookWithManager,
		endpointv3.SetupWebhookWithManager,
		groupv3.SetupWebhookWithManager,
		inheritroleassignmentv3.SetupWebhookWithManager,
		projectv3.SetupWebhookWithManager,
		roleassignmentv3.SetupWebhookWithManager,
		rolev3.SetupWebhookWithManager,
		servicev3.SetupWebhookWithManager,
		usermembershipv3.SetupWebhookWithManager,
		userv3.SetupWebhookWithManager,
		imageaccessacceptv2.SetupWebhookWithManager,
		imageaccessv2.SetupWebhookWithManager,
		imagev2.SetupWebhookWithManager,
		containerv1.SetupWebhookWithManager,
		orderv1.SetupWebhookWithManager,
		secretv1.SetupWebhookWithManager,
		l7policyv2.SetupWebhookWithManager,
		l7rulev2.SetupWebhookWithManager,
		listenerv2.SetupWebhookWithManager,
		loadbalancerv2.SetupWebhookWithManager,
		membersv2.SetupWebhookWithManager,
		memberv2.SetupWebhookWithManager,
		monitorv2.SetupWebhookWithManager,
		poolv2.SetupWebhookWithManager,
		quotav2.SetupWebhookWithManager,
		addressscopev2.SetupWebhookWithManager,
		floatingipassociatev2.SetupWebhookWithManager,
		floatingipv2.SetupWebhookWithManager,
		networkv2.SetupWebhookWithManager,
		portforwardingv2.SetupWebhookWithManager,
		portsecgroupassociatev2.SetupWebhookWithManager,
		portv2.SetupWebhookWithManager,
		qosbandwidthlimitrulev2.SetupWebhookWithManager,
		qosdscpmarkingrulev2.SetupWebhookWithManager,
		qosminimumbandwidthrulev2.SetupWebhookWithManager,
		qospolicyv2.SetupWebhookWithManager,
		quotav2networking.SetupWebhookWithManager,
		rbacpolicyv2.SetupWebhookWithManager,
		routerinterfacev2.SetupWebhookWithManager,
		routerroutev2.SetupWebhookWithManager,
		routerv2.SetupWebhookWithManager,
		secgrouprulev2.SetupWebhookWithManager,
		secgroupv2.SetupWebhookWithManager,
		subnetpoolv2.SetupWebhookWithManager,
		subnetroutev2.SetupWebhookWithManager,
		subnetv2.SetupWebhookWithManager,
		trunkv2.SetupWebhookWithManager,
		containerv1objectstorage.SetupWebhookWithManager,
		objectv1.SetupWebhookWithManager,
		tempurlv1.SetupWebhookWithManager,
		stackv1.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		securityservicev2.SetupWebhookWithManager,
		shareaccessv2.SetupWebhookWithManager,
		sharenetworkv2.SetupWebhookWithManager,
		sharev2.SetupWebhookWithManager,
		endpointgroupv2.SetupWebhookWithManager,
		ikepolicyv2.SetupWebhookWithManager,
		ipsecpolicyv2.SetupWebhookWithManager,
		servicev2.SetupWebhookWithManager,
		siteconnectionv2.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
