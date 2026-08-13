pipeline {
    agent any

    environment {
        HARBOR_URL     = '192.168.100.58'
        HARBOR_PROJECT = 'devops-apps'
        IMAGE_NAME     = 'my-app'
        IMAGE_TAG      = "${BUILD_NUMBER}"
        
        // URL Repo GitOps Manifest Kamu (Ganti 'username-kamu' dan 'demo-app-gitops' sesuai repo gitops kamu)
        GITOPS_REPO    = 'github.com/ditasetyakurniawan-droid/demo-app-gitops.git' 
    }

    stages {
        stage('Checkout Code') {
            steps {
                checkout scm
            }
        }

        stage('SonarQube Analysis') {
            steps {
                script {
                    // Mengambil tool sonar-scanner yang sudah didefinisikan di Global Tool Configuration
                    def scannerHome = tool 'sonar-scanner'
                    
                    withSonarQubeEnv('SonarQube') { 
                        sh """
                          ${scannerHome}/bin/sonar-scanner \
                            -Dsonar.projectKey=demo-app \
                            -Dsonar.projectName=demo-app \
                            -Dsonar.sources=.
                        """
                    }
                }
            }
        }

        stage('Build Docker Image') {
            steps {
                script {
                    echo "Building Docker Image..."
                    sh "docker build -t ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:${IMAGE_TAG} ."
                    // 🟢 TAMBAHKAN DOKER TAG LATEST DI SINI:
                    sh "docker tag ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:${IMAGE_TAG} ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:latest"
                }
            }
        }

        stage('Push Image to Harbor') {
            steps {
                script {
                    echo "Pushing Image to Harbor..."
                    withCredentials([usernamePassword(credentialsId: 'harbor-cred', usernameVariable: 'HARBOR_USER', passwordVariable: 'HARBOR_PASS')]) {
                        sh 'echo "$HARBOR_PASS" | docker login ' + HARBOR_URL + ' -u "$HARBOR_USER" --password-stdin'
                        sh "docker push ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:${IMAGE_TAG}"
                        sh "docker push ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:latest"
                        sh 'docker logout ' + HARBOR_URL
                    }
                }
            }
        }

        // 🟢 STAGE BARU 2: Update Tag Image di Repo GitOps Manifest agar ArgoCD Auto-Sync
        stage('Update GitOps Manifest') {
            steps {
                script {
                    echo "Updating Image Tag in GitOps Repository..."
                    // Menggunakan 'github-cred' (Credential GitHub Token yang kamu buat di Jenkins)
                    withCredentials([usernamePassword(credentialsId: 'github-token', usernameVariable: 'GIT_USER', passwordVariable: 'GIT_PASS')]) {
                        sh """
                            git config user.name "Jenkins CI"
                            git config user.email "jenkins@homelab.local"
                            
                            # Ubah tag image di file deployment.yaml
                            sed -i 's|image: ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:.*|image: ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:${IMAGE_TAG}|g' deployment.yaml
                            
                            # Commit dan Push ke Repo GitOps
                            git add deployment.yaml
                            git commit -m "chore: update image tag to ${IMAGE_TAG} [skip ci]" || echo "No changes to commit"
                            git push https://${GIT_USER}:${GIT_PASS}@${GITOPS_REPO} HEAD:main
                        """
                    }
                }
            }
        }
    }
}