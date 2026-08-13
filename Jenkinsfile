pipeline {
    agent any

    environment {
        HARBOR_URL     = '192.168.100.58'
        HARBOR_PROJECT = 'devops-apps'
        IMAGE_NAME     = 'my-app'
        IMAGE_TAG      = "${BUILD_NUMBER}"
        
        // URL Repo GitOps Manifest Kamu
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

        // 🟢 Stage Update Tag Image di Repo GitOps Manifest (Sudah Diperbaiki)
        stage('Update GitOps Manifest') {
            steps {
                script {
                    echo "Updating Image Tag in GitOps Repository..."
                    withCredentials([string(credentialsId: 'github-token', variable: 'GIT_TOKEN')]) {
                        sh """
                            # 1. Hapus folder gitops bekas build sebelumnya jika ada
                            rm -rf gitops-repo
                            
                            # 2. Clone repository GitOps Manifest
                            git clone https://${GIT_TOKEN}@${GITOPS_REPO} gitops-repo
                            
                            # 3. Masuk ke folder gitops-repo
                            cd gitops-repo
                            
                            # 4. Set identity git
                            git config user.name "Jenkins CI"
                            git config user.email "jenkins@homelab.local"
                            
                            # 5. Ubah tag image di file deployment.yaml
                            sed -i 's|image: ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:.*|image: ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:${IMAGE_TAG}|g' deployment.yaml
                            
                            # 6. Commit dan Push perubahan
                            git add deployment.yaml
                            git commit -m "chore: update image tag to ${IMAGE_TAG} [skip ci]" || echo "No changes to commit"
                            git push origin main
                        """
                    }
                }
            }
        }
    }
}