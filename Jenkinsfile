pipeline {
    agent any

    environment {
        HARBOR_URL     = '192.168.100.58'
        HARBOR_PROJECT = 'devops-apps'        // Sesuaikan dengan nama project di Harbor kamu
        IMAGE_NAME     = 'my-app'
        IMAGE_TAG      = "${BUILD_NUMBER}"
    }

    stages {
        stage('Checkout Code') {
            steps {
                checkout scm
            }
        }

        stage('Build Docker Image') {
            steps {
                script {
                    echo "Building Docker Image..."
                    sh "docker build -t ${HARBOR_URL}/${HARBOR_PROJECT}/${IMAGE_NAME}:${IMAGE_TAG} ."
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
                        sh 'docker logout ' + HARBOR_URL
                    }
                }
            }
        }
    }
}
