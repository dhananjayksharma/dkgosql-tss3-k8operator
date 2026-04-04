kubebuilder

 
mkdir dkgosql-tss3-k8operator

kubebuilder init --domain gomicroservicesrunner.in --repo github.com/dhananjayksharma/dkgosql-tss3-k8operator

kubebuilder create api --group infra --version v1  --kind TSS3Bucket --resource --controller

make manifests 

git clone https://github.com/dhananjayksharma/dkgosql-tss3-k8operator.git
git config user.name "dhananjay sharma"
git config user.email "dhananjayksharma@gmail.com"

git remote set-url origin https://dhananjayksharma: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@github.com/dhananjayksharma/dkgosql-s3-operator.git
minikube version && kubectl version --client && kubebuilder version && go version

minikube addons enable storage-provisioner

minikube addons enable default-storageclass

make manifests 

make install


kubectl get nodes

kubectl get storageclass 

k get crd s3buckets.infra.gomicroservicesrunner.in
k describe crd s3buckets.infra.gomicroservicesrunner.in

k get crd tss3buckets.infra.gomicroservicesrunner.in
k describe crd tss3buckets.infra.gomicroservicesrunner.in


